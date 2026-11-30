package jukebox

import (
	"os"
	"path/filepath"
	"testing"

	"lanops/spotify-jukebox/internal/config"

	"github.com/zmb3/spotify/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	if err := db.AutoMigrate(&BannedTerm{}); err != nil {
		t.Fatalf("migrate BannedTerm: %v", err)
	}
	return db
}

func makeTrack(id, name, album string, artists ...string) *spotify.FullTrack {
	sa := make([]spotify.SimpleArtist, 0, len(artists))
	for _, a := range artists {
		sa = append(sa, spotify.SimpleArtist{Name: a})
	}
	return &spotify.FullTrack{
		SimpleTrack: spotify.SimpleTrack{
			ID:      spotify.ID(id),
			Name:    name,
			Artists: sa,
		},
		Album: spotify.SimpleAlbum{Name: album},
	}
}

func TestCheckFullTrackIsBanned_WordInTrackName(t *testing.T) {
	c := &Client{db: newTestDB(t)}
	if _, err := c.CreateBannedTerm(BannedTerm{Type: "word", Value: "forbidden"}); err != nil {
		t.Fatal(err)
	}
	banned, err := c.CheckFullTrackIsBanned(makeTrack("id1", "This FORBIDDEN Thing", "Album", "Artist"))
	if err != nil {
		t.Fatal(err)
	}
	if !banned {
		t.Fatal("expected banned via case-insensitive track name match")
	}
}

func TestCheckFullTrackIsBanned_WordInAlbumName(t *testing.T) {
	c := &Client{db: newTestDB(t)}
	if _, err := c.CreateBannedTerm(BannedTerm{Type: "word", Value: "bad"}); err != nil {
		t.Fatal(err)
	}
	banned, err := c.CheckFullTrackIsBanned(makeTrack("id1", "Clean", "A Bad Album", "Artist"))
	if err != nil {
		t.Fatal(err)
	}
	if !banned {
		t.Fatal("expected banned via album name match")
	}
}

func TestCheckFullTrackIsBanned_TrackIDExact(t *testing.T) {
	c := &Client{db: newTestDB(t)}
	if _, err := c.CreateBannedTerm(BannedTerm{Type: "track", Value: "abc123"}); err != nil {
		t.Fatal(err)
	}
	banned, err := c.CheckFullTrackIsBanned(makeTrack("abc123", "Clean", "Clean", "Clean"))
	if err != nil {
		t.Fatal(err)
	}
	if !banned {
		t.Fatal("expected banned via exact track ID match")
	}
}

func TestCheckFullTrackIsBanned_TrackIDMismatch(t *testing.T) {
	c := &Client{db: newTestDB(t)}
	if _, err := c.CreateBannedTerm(BannedTerm{Type: "track", Value: "abc123"}); err != nil {
		t.Fatal(err)
	}
	banned, err := c.CheckFullTrackIsBanned(makeTrack("xyz999", "Clean", "Clean", "Clean"))
	if err != nil {
		t.Fatal(err)
	}
	if banned {
		t.Fatal("expected non-matching track ID to pass")
	}
}

func TestCheckFullTrackIsBanned_Clean(t *testing.T) {
	c := &Client{db: newTestDB(t)}
	if _, err := c.CreateBannedTerm(BannedTerm{Type: "word", Value: "forbidden"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.CreateBannedTerm(BannedTerm{Type: "track", Value: "banned-id"}); err != nil {
		t.Fatal(err)
	}
	banned, err := c.CheckFullTrackIsBanned(makeTrack("clean-id", "Clean Song", "Clean Album", "Clean Artist"))
	if err != nil {
		t.Fatal(err)
	}
	if banned {
		t.Fatal("expected clean track to pass")
	}
}

func TestDoesBannedTermExist(t *testing.T) {
	c := &Client{db: newTestDB(t)}
	if _, err := c.CreateBannedTerm(BannedTerm{Type: "word", Value: "term"}); err != nil {
		t.Fatal(err)
	}

	exists, err := c.doesBannedTermExist("term")
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Fatal("expected stored term to be reported as existing")
	}

	exists, err = c.doesBannedTermExist("nope")
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("expected unknown term to be reported as missing")
	}
}

func TestLoadBannedTermsFromFile_EmptyLocationsSkips(t *testing.T) {
	c := &Client{db: newTestDB(t)}
	if err := c.LoadBannedTermsFromFile(); err != nil {
		t.Fatalf("empty locations must not error, got %v", err)
	}
	var count int64
	if err := c.db.Model(BannedTerm{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected no banned terms, got %d", count)
	}
}

func TestLoadBannedTermsFromFile_MissingFileStillLoadsOtherList(t *testing.T) {
	dir := t.TempDir()
	wordsPath := filepath.Join(dir, "words.txt")
	if err := os.WriteFile(wordsPath, []byte("forbidden\nother\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	c := &Client{
		db: newTestDB(t),
		cfg: config.Config{BannedTerms: config.BannedTerms{
			TracksFileLocation: filepath.Join(dir, "missing-tracks.txt"),
			WordsFileLocation:  wordsPath,
		}},
	}

	if err := c.LoadBannedTermsFromFile(); err == nil {
		t.Fatal("expected an error for the missing tracks file")
	}

	var count int64
	if err := c.db.Model(BannedTerm{}).Where("type = ?", "word").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("words list should still load when the tracks file is missing, got %d word terms", count)
	}
}

func TestLoadBannedTermsFromFile_LoadsBothLists(t *testing.T) {
	dir := t.TempDir()
	tracksPath := filepath.Join(dir, "tracks.txt")
	wordsPath := filepath.Join(dir, "words.txt")
	if err := os.WriteFile(tracksPath, []byte("track-id-1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wordsPath, []byte("FORBIDDEN\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	c := &Client{
		db: newTestDB(t),
		cfg: config.Config{BannedTerms: config.BannedTerms{
			TracksFileLocation: tracksPath,
			WordsFileLocation:  wordsPath,
		}},
	}

	if err := c.LoadBannedTermsFromFile(); err != nil {
		t.Fatalf("expected both lists to load, got %v", err)
	}

	var terms []BannedTerm
	if err := c.db.Order("type").Find(&terms).Error; err != nil {
		t.Fatal(err)
	}
	if len(terms) != 2 {
		t.Fatalf("expected 2 banned terms, got %d (%+v)", len(terms), terms)
	}
	if terms[0].Type != "track" || terms[0].Value != "track-id-1" {
		t.Fatalf("unexpected track term: %+v", terms[0])
	}
	if terms[1].Type != "word" || terms[1].Value != "forbidden" {
		t.Fatalf("word terms should be lowercased: %+v", terms[1])
	}
}
