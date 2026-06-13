package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
	"github.com/sirupsen/logrus"

	"stepabank/internal/config"
)

type CBRService struct {
	client *http.Client
	Margin float64
	log    *logrus.Logger
}

func NewCBRService(cfg *config.Config, log *logrus.Logger) *CBRService {
	return &CBRService{
		client: &http.Client{Timeout: 10 * time.Second},
		Margin: cfg.BankRateMargin,
		log:    log,
	}
}

func (s *CBRService) GetKeyRate(ctx context.Context) (float64, error) {
	soapRequest := buildSOAPRequest()
	rawBody, err := s.sendRequest(ctx, soapRequest)
	if err != nil {
		return 0, err
	}
	rate, err := parseXMLResponse(rawBody)
	if err != nil {
		return 0, err
	}
	return rate + s.Margin, nil
}

func buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
    <soap12:Body>
        <KeyRate xmlns="http://web.cbr.ru/">
            <fromDate>%s</fromDate>
            <ToDate>%s</ToDate>
        </KeyRate>
    </soap12:Body>
</soap12:Envelope>`, fromDate, toDate)
}

func (s *CBRService) sendRequest(ctx context.Context, soapRequest string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		bytes.NewBuffer([]byte(soapRequest)),
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cbr request failed: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read cbr response: %w", err)
	}
	return rawBody, nil
}

func parseXMLResponse(rawBody []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(rawBody); err != nil {
		return 0, fmt.Errorf("parse xml: %w", err)
	}
	krElements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(krElements) == 0 {
		return 0, errors.New("key rate data not found")
	}
	latestKR := krElements[0]
	rateElement := latestKR.FindElement("./Rate")
	if rateElement == nil {
		return 0, errors.New("rate tag missing")
	}
	rateStr := rateElement.Text()
	var rate float64
	if _, err := fmt.Sscanf(rateStr, "%f", &rate); err != nil {
		return 0, fmt.Errorf("convert rate: %w", err)
	}
	return rate, nil
}
