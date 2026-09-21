package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mailtrap/mailtrap-go"
	"github.com/mgiks/gether/shared/contracts"
)

type Service interface {
	HandleEmailMessage(ctx context.Context, msg EmailMessage) error
}

type EmailMessage struct {
	Type contracts.Contract
	Data json.RawMessage
}

type service struct {
	apiToken string
}

func (s service) HandleEmailMessage(ctx context.Context, msg EmailMessage) error {
	switch msg.Type {
	case contracts.EmailCmdSendRegistrationCode:
		fmt.Println("send registration code")
	}

	return nil
}

func NewService(apiToken string) service {
	return service{
		apiToken: apiToken,
	}
}

func (s service) sendEmail(ctx context.Context, to, subject, body string) error {
	client, err := mailtrap.NewClient(s.apiToken)
	if err != nil {
		return fmt.Errorf("failed to create mailtrap client: %w", err)
	}

	resp, _, err := client.Send(ctx, &mailtrap.SendRequest{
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
