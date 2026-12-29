package domain

import (
	"context"
)

type GeminiSlipData struct {
	Amount             float64 `json:"amount"`
	Currency           string  `json:"currency"`
	ExchangeRate       float64 `json:"exchange_rate"`
	SummaryNote        string  `json:"summary_note"`
	SenderName         string  `json:"sender_name"`
	ReceiverName       string  `json:"receiver_name"`
	AppName            string  `json:"app_name"`
	DestinationAppName string  `json:"destination_app_name"`
	TransTime          string  `json:"trans_time"`
}

type GeminiSlipRepository interface {
	ExtractData(ctx context.Context, imageData []byte) (*GeminiSlipData, error)
}
