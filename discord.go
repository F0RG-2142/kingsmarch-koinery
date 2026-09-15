package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"kingsmarch-koinery/render"
)

const analyzeInterval = 4 * time.Hour

type discordEmbed struct {
	Title       string        `json:"title"`
	Description string        `json:"description,omitempty"`
	Color       int           `json:"color"`
	Timestamp   string        `json:"timestamp"`
	Image       *discordImage `json:"image,omitempty"`
}

type discordImage struct {
	URL string `json:"url"`
}

type discordPayload struct {
	Embeds   []discordEmbed `json:"embeds"`
	Username string         `json:"username,omitempty"`
}

func analyzeAndSend(db *sql.DB, webhookURLs []string, league string) {
	recs, err := analyze(db, time.Now())
	if err != nil {
		log.Printf("analysis: %v", err)
		return
	}
	if err := sendAnalysisDiscord(webhookURLs, recs, time.Now(), league); err != nil {
		log.Printf("send discord: %v", err)
		return
	}
	log.Printf("sent analysis to discord (%d pairs)", len(recs))
}

func sendAnalysisDiscord(webhookURLs []string, recs []recommendation, now time.Time, league string) error {
	img := render.Table(recs, league, "PoE2 Currency Analysis")

	tmp, err := os.CreateTemp("", "poe2-analysis-*.png")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := png.Encode(tmp, img); err != nil {
		return err
	}
	tmp.Close()

	var errs []error
	for _, url := range webhookURLs {
		if err := sendMultipart(url, tmp.Name(), now); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", url, err))
		}
	}
	return errors.Join(errs...)
}

func sendMultipart(webhookURL, imagePath string, now time.Time) error {
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)

	f, err := os.Open(imagePath)
	if err != nil {
		return err
	}
	defer f.Close()
	filePart, err := mw.CreateFormFile("files[0]", filepath.Base(imagePath))
	if err != nil {
		return err
	}
	if _, err := io.Copy(filePart, f); err != nil {
		return err
	}

	payload := discordPayload{
		Username: "PoE2 Scout",
		Embeds: []discordEmbed{{
			Title:       "PoE2 Currency Analysis",
			Description: "All prices in Exalted Orbs. Bulk = order \u2265 500",
			Color:       0xf1c40f,
			Timestamp:   now.UTC().Format(time.RFC3339),
			Image:       &discordImage{URL: "attachment://" + filepath.Base(imagePath)},
		}},
	}
	pj, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := mw.WriteField("payload_json", string(pj)); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, webhookURL, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("discord returned status %d", resp.StatusCode)
	}
	return nil
}
