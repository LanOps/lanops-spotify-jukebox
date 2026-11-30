package jukebox

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/zmb3/spotify/v2"
)

var ErrTrackBanned = errors.New("Track is banned")

type BannedTerm struct {
	Type  string
	Value string
}

// LoadBannedTermsFromFile imports the optional banned-term lists into the DB.
// An empty file location skips that list. Failures are returned but do not stop
// the other list from loading, so callers can log them and keep starting up.
func (c *Client) LoadBannedTermsFromFile() error {
	var errs []error
	if err := c.loadBannedTermsFile(c.cfg.BannedTerms.TracksFileLocation, "track"); err != nil {
		errs = append(errs, err)
	}
	if err := c.loadBannedTermsFile(c.cfg.BannedTerms.WordsFileLocation, "word"); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (c *Client) loadBannedTermsFile(location string, termType string) error {
	if location == "" {
		return nil
	}

	file, err := os.Open(location)
	if err != nil {
		return fmt.Errorf("open banned terms file %q: %w", location, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value := scanner.Text()
		if termType == "word" {
			value = strings.ToLower(value)
		}
		isBanned, err := c.doesBannedTermExist(value)
		if err != nil {
			return err
		}
		if !isBanned {
			_, err := c.CreateBannedTerm(BannedTerm{Type: termType, Value: value})
			if err != nil {
				return err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read banned terms file %q: %w", location, err)
	}
	return nil
}

func (c *Client) CreateBannedTerm(bannedTerm BannedTerm) (BannedTerm, error) {
	result := c.db.Create(&bannedTerm)
	if result.Error != nil {
		return bannedTerm, result.Error
	}
	return bannedTerm, nil
}

func (c *Client) CheckFullTrackIsBanned(fullTrack *spotify.FullTrack) (bool, error) {
	var bannedTerms []BannedTerm
	if err := c.db.Find(&bannedTerms).Error; err != nil {
		return true, err
	}
	for _, bannedTerm := range bannedTerms {
		if bannedTerm.Type == "word" {
			fmt.Println("we are checking")
			if strings.Contains(strings.ToLower(fullTrack.Name), bannedTerm.Value) || strings.Contains(strings.ToLower(fullTrack.Album.Name), bannedTerm.Value) {
				return true, nil
			}
			for _, artist := range fullTrack.Artists {
				if strings.Contains(artist.Name, bannedTerm.Value) {
					return true, nil
				}
			}
		}
		if bannedTerm.Type == "track" && bannedTerm.Value == fullTrack.ID.String() {
			return true, nil
		}
	}
	return false, nil
}

func (c *Client) doesBannedTermExist(searchTerm string) (bool, error) {
	var count int64
	if err := c.db.Model(BannedTerm{}).Where("value = ?", strings.ToLower(searchTerm)).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	return false, nil
}
