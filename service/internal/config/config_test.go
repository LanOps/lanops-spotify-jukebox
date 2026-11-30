package config

import "testing"

func TestLoad_BannedTermsLocationsOptional(t *testing.T) {
	t.Setenv("DB_PATH", "jukebox.db")
	t.Setenv("VOTE_COUNT_TO_SKIP", "5")
	t.Setenv("SPOTIFY_ID", "id")
	t.Setenv("SPOTIFY_SECRET", "secret")
	t.Setenv("SPOTIFY_FALLBACK_PLAYLIST_ID", "spotify:playlist:0000000000000000000000")
	t.Setenv("API_ADMIN_USERNAME", "admin")
	t.Setenv("API_ADMIN_PASSWORD", "admin")
	t.Setenv("API_PORT", "9999")
	t.Setenv("API_AUTH_CALLBACK_URL", "http://127.0.0.1:9999/auth/callback")
	t.Setenv("BANNED_TERMS_TRACKS_FILE_LOCATION", "")
	t.Setenv("BANNED_TERMS_WORDS_FILE_LOCATION", "")

	cfg := Load()

	if cfg.BannedTerms.TracksFileLocation != "" {
		t.Fatalf("expected empty tracks file location, got %q", cfg.BannedTerms.TracksFileLocation)
	}
	if cfg.BannedTerms.WordsFileLocation != "" {
		t.Fatalf("expected empty words file location, got %q", cfg.BannedTerms.WordsFileLocation)
	}
}
