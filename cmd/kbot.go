/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	telebot "gopkg.in/telebot.v3"
)

var (
	// TeleToken bot
	TeleToken = os.Getenv("TELE_TOKEN")
)

// kbotCmd represents the kbot command
var kbotCmd = &cobra.Command{
	Use:     "kbot",
	Aliases: []string{"start"},
	Short:   "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("kbot %s started\n", appVersion)

		kbot, err := telebot.NewBot(telebot.Settings{
			URL:    "",
			Token:  TeleToken,
			Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
		})

		if err != nil {
			log.Fatalf("Please check TELE_TOKEN env variable. %s", err)
			return
		}

		// Initialize OpenTelemetry metrics
		ctx := cmd.Context()

		mp, helloRequests, err := initMetrics(ctx)
		if err != nil {
			log.Printf("Metrics initialization failed: %v", err)
		}

		if mp != nil {
			defer func() {
				shutdownCtx, cancel := context.WithTimeout(
					context.Background(),
					5*time.Second,
				)
				defer cancel()

				if err := mp.Shutdown(shutdownCtx); err != nil {
					log.Printf("Metrics shutdown failed: %v", err)
				}
			}()
		}

		// Initialize OpenTelemetry tracing
		tp, err := initTracing(ctx)
		if err != nil {
			log.Printf("Tracing initialization failed: %v", err)
		}

		if tp != nil {
			defer func() {
				shutdownCtx, cancel := context.WithTimeout(
					context.Background(),
					5*time.Second,
				)
				defer cancel()

				if err := tp.Shutdown(shutdownCtx); err != nil {
					log.Printf("Tracing shutdown failed: %v", err)
				}
			}()
		}

		tracer := otel.Tracer("kbot")

		// Telegram message handler
		kbot.Handle(telebot.OnText, func(m telebot.Context) error {
			payload := m.Message().Payload

			if payload == "" {
				payload = m.Text()
			}

			switch payload {
			case "hello":
				traceCtx, span := tracer.Start(
					ctx,
					"kbot.hello",
					trace.WithNewRoot(),
				)
				defer span.End()

				logWithTrace(traceCtx, "Hello command received")

				// Increment the existing OpenTelemetry counter
				if helloRequests != nil {
					helloRequests.Add(traceCtx, 1)
				}

				// Create a child span for the Telegram response
				sendCtx, sendSpan := tracer.Start(
					traceCtx,
					"telegram.send",
					trace.WithSpanKind(trace.SpanKindClient),
				)
				defer sendSpan.End()

				logWithTrace(sendCtx, "Sending Telegram response")

				err := m.Send(fmt.Sprintf("Hello I'm Kbot %s!", appVersion))
				if err != nil {
					sendSpan.SetStatus(codes.Error, "Telegram send failed")
					span.SetStatus(codes.Error, "Telegram send failed")
					logWithTrace(sendCtx, "Telegram response failed")
					return err
				}

				logWithTrace(sendCtx, "Telegram response sent")
				return nil
			}

			return nil
		})

		kbot.Start()
	},
}

func init() {
	rootCmd.AddCommand(kbotCmd)
}
