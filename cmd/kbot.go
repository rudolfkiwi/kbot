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

		// Telegram message handler
		kbot.Handle(telebot.OnText, func(m telebot.Context) error {
			payload := m.Message().Payload

			if payload == "" {
				payload = m.Text()
			}

			switch payload {
			case "hello":
				log.Print("Hello command received")

				// Increment the OpenTelemetry counter
				if helloRequests != nil {
					helloRequests.Add(ctx, 1)
				}

				return m.Send(fmt.Sprintf("Hello I'm Kbot %s!", appVersion))
			}

			return nil
		})

		kbot.Start()
	},
}

func init() {
	rootCmd.AddCommand(kbotCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// kbotCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// kbotCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
