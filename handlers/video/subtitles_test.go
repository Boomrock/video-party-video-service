package video

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestSubtitleTracks(t *testing.T) {
	store := &testSubtitleStore{tracks: map[string][]byte{}}
	router := chi.NewRouter()
	router.Get("/subtitles", ListSubtitles(store))
	router.Get("/subtitles/{language}", SubtitleTrack(store))
	router.Post("/subtitles/{language}", SubtitleTrack(store))

	request := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
		if response.Code != status {
			t.Fatalf("%s %s: got %d, want %d (%s)", method, path, response.Code, status, response.Body)
		}
		return response
	}

	const english = "WEBVTT\n\n00:00:00.000 --> 00:00:03.000\nHello\n"
	const russian = "\uFEFFWEBVTT\r\n\r\n00:00:00.000 --> 00:00:03.000\r\nПривет\r\n"
	request("POST", "/subtitles/en?file_name=video", english, http.StatusNoContent)
	request("POST", "/subtitles/RU?file_name=video", russian, http.StatusNoContent)

	list := request("GET", "/subtitles?file_name=video", "", http.StatusOK)
	if got := strings.TrimSpace(list.Body.String()); got != `["en","ru"]` {
		t.Fatalf("unexpected language list: %s", got)
	}
	track := request("GET", "/subtitles/ru?file_name=video", "", http.StatusOK)
	if track.Body.String() != russian || track.Header().Get("Content-Type") != "text/vtt; charset=utf-8" {
		t.Fatalf("unexpected Russian track: %q, %v", track.Body.String(), track.Header())
	}
	request("POST", "/subtitles/en?file_name=video", "WEBVTT-not-a-header\n", http.StatusBadRequest)
	request("POST", "/subtitles/en?file_name=video", strings.Repeat("a", maxSubtitleSize+1), http.StatusRequestEntityTooLarge)
	track = request("GET", "/subtitles/en?file_name=video", "", http.StatusOK)
	if track.Body.String() != english {
		t.Fatalf("invalid upload changed the English track: %q", track.Body.String())
	}
	request("POST", "/subtitles/en?file_name=missing", english, http.StatusNotFound)
}

type testSubtitleStore struct {
	tracks map[string][]byte
}

func (s *testSubtitleStore) ListSubtitleLanguages(fileName string) ([]string, error) {
	languages := []string{}
	for language := range s.tracks {
		languages = append(languages, language)
	}
	slices.Sort(languages)
	return languages, nil
}

func (s *testSubtitleStore) GetSubtitle(fileName, language string) ([]byte, error) {
	contents, exists := s.tracks[language]
	if !exists {
		return nil, sql.ErrNoRows
	}
	return contents, nil
}

func (s *testSubtitleStore) SaveSubtitle(fileName, language string, contents []byte) error {
	if fileName != "video" {
		return sql.ErrNoRows
	}
	s.tracks[language] = contents
	return nil
}
