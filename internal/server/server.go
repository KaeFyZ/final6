package server

/*
В этом пакете вы реализуете функцию для создания http-сервера.
Алгоритм реализации:
Создайте структуру сервера с полями для логгера (log.Logger) и http-сервера (http.Server).
Создайте функцию, в которой нужно создать http-роутер. Функция принимает log.Logger и возвращает экземпляр структуры вашего сервера.
Зарегистрируйте ваши хендлеры в http-роутере.
Создайте экземпляр структуры http.Server. Для настройки вашего сервера используйте следующие поля:
Addr — используйте порт 8080.
Handler — передайте ваш http-роутер.
ErrorLog — передайте ваш логгер.
ReadTimeout — таймаут для чтения. 5 секунд.
WriteTimeout — таймаут для записи. 10 секунд.
IdleTimeout — таймаут ожидания следующего запроса. 15 секунд.
Верните ссылку на ваш сервер.
*/

import (
	"log"
	"net/http"
	"time"

	"final6/internal/handlers"
)

// Server структура для хранения логгера и http-сервера
type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

// NewServer создает и настраивает новый http-сервер
func NewServer(logger *log.Logger) *Server {
	// Создаем http-роутер
	mux := http.NewServeMux()
	// Регистрируем хендлеры
	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)
	// Создаем экземпляр http-сервера с необходимыми настройками
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
	// Возвращаем ссылку на наш сервер
	return &Server{
		Logger:     logger,
		HTTPServer: httpServer,
	}
}

// Start запускает HTTP-сервер и возвращает ошибку, если она произошла.
func (s *Server) Start() error {
	return s.HTTPServer.ListenAndServe()
}
