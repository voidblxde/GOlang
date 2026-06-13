export interface User {
  id: string;
  username: string;
  email: string;
  created_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface Account {
  id: string;
  user_id: string;
  balance: number;
  currency: string;
  created_at: string;
}

export interface Transaction {
  id: string;
  account_id: string;
  type: string;
  amount: number;
  description?: string;
  related_account?: string;
  created_at: string;
}

export interface Card {
  id: string;
  user_id: string;
  account_id: string;
  created_at: string;
}

export interface CardDetails {
  id: string;
  account_id: string;
  number: string;
  expiry: string;
  cvv?: string;
  created_at: string;
}

export interface Credit {
  id: string;
  user_id: string;
  account_id: string;
  principal: number;
  interest_rate: number;
  term_months: number;
  monthly_payment: number;
  remaining: number;
  status: string;
  created_at: string;
}

export interface PaymentSchedule {
  id: string;
  credit_id: string;
  due_date: string;
  amount: number;
  penalty: number;
  status: string;
  paid_at?: string;
}

export interface Analytics {
  monthly_income: number;
  monthly_expenses: number;
  credit_load: number;
  active_credits: number;
  total_credit_remaining: number;
  central_bank_rate: number;
  effective_credit_rate: number;
}

export interface BalancePrediction {
  account_id: string;
  days: number;
  predictions: { date: string; balance: number }[];
}

export function formatRub(amount: number) {
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency: 'RUB',
    maximumFractionDigits: 2,
  }).format(amount);
}

export function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString('ru-RU', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
}
