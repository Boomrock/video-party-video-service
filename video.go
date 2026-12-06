package main

import (
	"fmt"
	"net/http"
	"time"
	"video/database"
	"video/handlers/video"
	"video/logger"
	"video/streamer"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

// 1. Создание комнаты
// 2. Закачка на сервер
// 3. Синхронизация видео

func main() {
	sqllite, err := database.New("./sqlite.db")
	if err != nil {
		fmt.Printf("база данных не открылась: %v\n", err)
		return
	}
	err = sqllite.CreateTable()
	if err != nil {
		fmt.Printf("база данных не создалась: %v\n", err)
		return
	}
	streamer := streamer.FileStreamer{}
	// Регистрируем обработчик

	router := chi.NewRouter()
	router.Use(logger.Middlerware)                   // Логирование запросов
	router.Use(middleware.Recoverer)                 // Восстановление после паники
	router.Use(middleware.Timeout(30 * time.Second)) // Таймаут на обработку

	router.Route("/video", func(r chi.Router) {
		r.Use(CORSMiddleware)
		r.Get("/", video.Sender(&streamer, sqllite))
		r.Get("/all", video.GetAllVideo(sqllite))
		r.Post("/upload", video.Upload(sqllite))
		r.Get("/delete", video.Delete(sqllite))
		r.Get("/subtitles", video.ListSubtitles(sqllite))
		r.Get("/subtitles/{language}", video.SubtitleTrack(sqllite))
		r.Post("/subtitles/{language}", video.SubtitleTrack(sqllite))
		r.Get("/hls/*", video.HLSHandler())
	})

	fmt.Println("Сервер запущен на http://localhost:3030")
	http.ListenAndServe(":3030", router)
}
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "*")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
