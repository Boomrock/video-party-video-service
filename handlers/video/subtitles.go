package video

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

const maxSubtitleSize = 2 * 1024 * 1024

var subtitleLanguage = regexp.MustCompile(`^[a-z]{2,8}(-[a-z0-9]{1,8})*$`)

type subtitleStore interface {
	ListSubtitleLanguages(fileName string) ([]string, error)
	GetSubtitle(fileName, language string) ([]byte, error)
	SaveSubtitle(fileName, language string, contents []byte) error
}

func ListSubtitles(store subtitleStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fileName := r.URL.Query().Get("file_name")
		if fileName == "" {
			http.Error(w, "Укажите идентификатор видео", http.StatusBadRequest)
			return
		}
		languages, err := store.ListSubtitleLanguages(fileName)
		if err != nil {
			subtitleStorageError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(languages)
	}
}

func SubtitleTrack(store subtitleStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fileName := r.URL.Query().Get("file_name")
		language := strings.ToLower(r.PathValue("language"))
		if fileName == "" || len(language) > 63 || !subtitleLanguage.MatchString(language) {
			http.Error(w, "Укажите идентификатор видео и код языка (например, ru или en)", http.StatusBadRequest)
			return
		}

		if r.Method == http.MethodPost {
			uploadSubtitle(w, r, store, fileName, language)
			return
		}

		contents, err := store.GetSubtitle(fileName, language)
		if err != nil {
			subtitleStorageError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(contents)
	}
}

func uploadSubtitle(w http.ResponseWriter, r *http.Request, store subtitleStore, fileName, language string) {
	contents, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSubtitleSize))
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			http.Error(w, "Размер файла субтитров превышает 2 МиБ", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Не удалось прочитать файл субтитров", http.StatusBadRequest)
		return
	}
	if !hasWebVTTHeader(contents) {
		http.Error(w, "Загрузите файл WebVTT в UTF-8", http.StatusBadRequest)
		return
	}
	if err := store.SaveSubtitle(fileName, language, contents); err != nil {
		subtitleStorageError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func hasWebVTTHeader(contents []byte) bool {
	if !utf8.Valid(contents) || bytes.IndexByte(contents, 0) >= 0 {
		return false
	}
	contents = bytes.TrimPrefix(contents, []byte("\uFEFF"))
	lineEnd := bytes.IndexAny(contents, "\r\n")
	if lineEnd < 0 {
		return false
	}
	header := contents[:lineEnd]
	return bytes.Equal(header, []byte("WEBVTT")) ||
		((bytes.HasPrefix(header, []byte("WEBVTT ")) || bytes.HasPrefix(header, []byte("WEBVTT\t"))) &&
			!bytes.Contains(header, []byte("-->")))
}

func subtitleStorageError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Видео или дорожка субтитров не найдены", http.StatusNotFound)
		return
	}
	slog.Error("Ошибка хранилища субтитров", "error", err)
	http.Error(w, "Ошибка хранилища субтитров", http.StatusInternalServerError)
}
