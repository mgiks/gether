package service

import (
	"context"
	"fmt"

	"github.com/mailtrap/mailtrap-go"
)

type Service interface {
	SendEmail(ctx context.Context, to, subject, body string) error
}

type service struct {
	apiToken string
}

func (s service) SendEmail(ctx context.Context, to, subject, body string) error {
	client, err := mailtrap.NewClient(s.apiToken)
	if err != nil {
		return fmt.Errorf("failed to create mailtrap client: %w", err)
	}

	resp, _, err := client.Send(context.Background(), &mailtrap.SendRequest{
		From:    mailtrap.Address{Email: "hello@example.com", Name: "Mailtrap Test"},
		To:      []mailtrap.Address{{Email: to}},
		Subject: subject,
		Text:    body,
	})
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	fmt.Println("response success", resp.Success)

	return nil
}

func NewService(apiToken string) service {
	return service{
		apiToken: apiToken,
	}
}
