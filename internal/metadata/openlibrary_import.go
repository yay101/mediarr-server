package metadata

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mediarr-server/internal/database"
)

type OLWork struct {
	Key            string         `json:"key"`
	Title          string         `json:"title"`
	Subtitle       string         `json:"subtitle,omitempty"`
	Description    interface{}    `json:"description,omitempty"`
	Created        OLDate         `json:"created"`
	LastModified   OLDate         `json:"last_modified"`
	Type           string         `json:"type"`
	Revision       int            `json:"revision"`
	LatestRevision int            `json:"latest_revision"`
	EmbeddedData   map[string]any `json:"--data"`
	Covers         []int          `json:"covers,omitempty"`
	Subjects       []string       `json:"subjects,omitempty"`
	SubjectPlaces  []string       `json:"subject_places,omitempty"`
	SubjectPeople  []string       `json:"subject_people,omitempty"`
	SubjectTimes   []string       `json:"subject_times,omitempty"`
	Locations      []string       `json:"locations,omitempty"`
	Authors        []OLAuthorRef  `json:"authors,omitempty"`
	FirstSentence  interface{}    `json:"first_sentence,omitempty"`
	Excerpts       []OLExcerpt    `json:"excerpts,omitempty"`
	TitlePrefix    string         `json:"title_prefix,omitempty"`
	WorkType       string         `json:"work_type,omitempty"`
	Works          []string       `json:"works,omitempty"`
	// Edition-specific fields
	ISBN13        []string `json:"isbn_13,omitempty"`
	ISBN10        []string `json:"isbn_10,omitempty"`
	Publishers    []string `json:"publishers,omitempty"`
	PublishDate   string   `json:"publish_date,omitempty"`
	NumberOfPages int      `json:"number_of_pages,omitempty"`
	PhysicalDims  string   `json:"physical_dimensions,omitempty"`
	PhysicalPrice string   `json:"physical_format,omitempty"`
	CatalogSource string   `json:"source_records,omitempty"`
	LCCN          string   `json:"lccn,omitempty"`
	OCLC          []string `json:"oclc_numbers,omitempty"`
}

type OLDate struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type OLAuthorRef struct {
	Author struct {
		Key string `json:"key"`
	} `json:"author"`
	Type string `json:"type"`
}

type OLExcerpt struct {
	Excerpt string `json:"excerpt"`
	Source  string `json:"source"`
}

type ImportProgress struct {
	Total   int64 `json:"total"`
	Current int64 `json:"current"`
	Success int64 `json:"success"`
	Failed  int64 `json:"failed"`
}

type OpenLibraryImporter struct {
	db         *database.DB
	batchSize  int
	maxRecords int64
	progress   ImportProgress
}

func NewOpenLibraryImporter(db *database.DB, maxRecords int64) *OpenLibraryImporter {
	return &OpenLibraryImporter{
		db:         db,
		batchSize:  1000,
		maxRecords: maxRecords,
		progress:   ImportProgress{},
	}
}

func (imp *OpenLibraryImporter) DownloadAndImport(url string) error {
	log.Printf("Streaming Open Library dump from %s", url)

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	gzReader, err := gzip.NewReader(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzReader.Close()

	scanner := bufio.NewScanner(gzReader)
	scanner.Buffer(make([]byte, 1024*1024), 10*1024*1024)

	lineNum := int64(0)
	startTime := time.Now()

	for scanner.Scan() {
		lineNum++
		if imp.maxRecords > 0 && lineNum > imp.maxRecords {
			log.Printf("Reached max records limit: %d", imp.maxRecords)
			break
		}

		if lineNum%100000 == 0 {
			elapsed := time.Since(startTime)
			rate := float64(lineNum) / elapsed.Seconds()
			log.Printf("Processed %d records (%.1f records/sec, success: %d, failed: %d)",
				lineNum, rate, imp.progress.Success, imp.progress.Failed)
		}

		var work OLWork
		line := scanner.Text()
		if err := json.Unmarshal([]byte(line), &work); err != nil {
			imp.progress.Failed++
			continue
		}

		if err := imp.processWork(&work); err != nil {
			imp.progress.Failed++
			continue
		}

		imp.progress.Success++
		imp.progress.Current = lineNum
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error: %w", err)
	}

	log.Printf("Import complete: %d total, %d success, %d failed in %v",
		lineNum, imp.progress.Success, imp.progress.Failed, time.Since(startTime))

	return nil
}

func (imp *OpenLibraryImporter) ImportFromFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzReader.Close()

	scanner := bufio.NewScanner(gzReader)
	scanner.Buffer(make([]byte, 1024*1024), 10*1024*1024)

	lineNum := int64(0)
	startTime := time.Now()

	for scanner.Scan() {
		lineNum++
		if imp.maxRecords > 0 && lineNum > imp.maxRecords {
			log.Printf("Reached max records limit: %d", imp.maxRecords)
			break
		}

		if lineNum%100000 == 0 {
			elapsed := time.Since(startTime)
			rate := float64(lineNum) / elapsed.Seconds()
			log.Printf("Processed %d records (%.1f records/sec, success: %d, failed: %d)",
				lineNum, rate, imp.progress.Success, imp.progress.Failed)
		}

		var work OLWork
		line := scanner.Text()
		if err := json.Unmarshal([]byte(line), &work); err != nil {
			imp.progress.Failed++
			continue
		}

		if err := imp.processWork(&work); err != nil {
			imp.progress.Failed++
			continue
		}

		imp.progress.Success++
		imp.progress.Current = lineNum
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error: %w", err)
	}

	log.Printf("Import complete: %d total, %d success, %d failed in %v",
		lineNum, imp.progress.Success, imp.progress.Failed, time.Since(startTime))

	return nil
}

func (imp *OpenLibraryImporter) processWork(work *OLWork) error {
	workID := strings.TrimPrefix(work.Key, "/works/")

	title := work.Title
	if work.Subtitle != "" {
		title = fmt.Sprintf("%s: %s", title, work.Subtitle)
	}

	description := ""
	if work.Description != nil {
		switch d := work.Description.(type) {
		case string:
			description = d
		case map[string]any:
			if v, ok := d["value"].(string); ok {
				description = v
			}
		}
	}

	if len(description) > 5000 {
		description = description[:5000]
	}

	genres := strings.Join(work.Subjects, ", ")

	year := 0
	if work.PublishDate != "" {
		year = extractYear(work.PublishDate)
	}

	posterURL := ""
	if len(work.Covers) > 0 {
		coverID := work.Covers[0]
		posterURL = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-L.jpg", coverID)
	}

	var isbn13, isbn10 string
	if len(work.ISBN13) > 0 {
		isbn13 = work.ISBN13[0]
	}
	if len(work.ISBN10) > 0 {
		isbn10 = work.ISBN10[0]
	}

	metadata := map[string]interface{}{
		"isbn_13":      isbn13,
		"isbn_10":      isbn10,
		"publishers":   work.Publishers,
		"publish_date": work.PublishDate,
		"pages":        work.NumberOfPages,
		"lccn":         work.LCCN,
		"oclc":         work.OCLC,
		"dimensions":   work.PhysicalDims,
		"format":       work.PhysicalPrice,
	}

	metadataJSON, _ := json.Marshal(metadata)

	item := &database.MediaItem{
		Title:          title,
		MediaType:      database.MediaTypeBook,
		Year:           year,
		Description:    description,
		ExternalSource: "openlibrary",
		ExternalID:     workID,
		PosterURL:      posterURL,
		Genres:         genres,
		Metadata:       string(metadataJSON),
	}

	_, err := imp.db.CreateMediaItem(item)
	return err
}

func extractYear(dateStr string) int {
	dateStr = strings.TrimSpace(dateStr)

	// Try to find 4-digit year in string
	for i := 0; i <= len(dateStr)-4; i++ {
		if y, err := strconv.Atoi(dateStr[i : i+4]); err == nil && y >= 1000 && y <= 2100 {
			return y
		}
	}

	return 0
}

func (imp *OpenLibraryImporter) GetProgress() ImportProgress {
	return imp.progress
}

func (imp *OpenLibraryImporter) ImportFromURL(url string) error {
	tmpDir := "/var/www/mediarr-project"
	fileName := filepath.Base(url)
	tmpPath := filepath.Join(tmpDir, fileName)

	log.Printf("Downloading %s to %s", url, tmpPath)

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	out, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	_, err = io.Copy(out, resp.Body)
	out.Close()
	if err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	defer os.Remove(tmpPath)

	return imp.ImportFromFile(tmpPath)
}
