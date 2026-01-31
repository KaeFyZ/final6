package handlers

/*
В этом пакете вы реализуете два хендлера.
Для корневого эндпоинта / нужно реализовать хендлер, который возвращает HTML из файла index.html.
Второй хендлер для эндпоинта /upload должен выполнять следующие действия:
Парсить html-форму из файла index.html.
Получить файл из формы (не забудьте его закрыть).
Прочитать данные из файла.
Передать эти данные в функцию автоопределения из пакета service, которую вы создали, чтобы получить переконвертируемую строку.
Создать локальный файл. Эта операция обычно небезопасна и так делать не рекомендуется, но в рамках нашего задания хотелось бы более наглядного результата, поэтому мы решились на этот шаг, ради видимого результата. А вообще, обычно используют временные файлы.
Записать в локальный файл результат конвертации строки. Для генерации имени файла вы можете использовать время с помощью time.Now().UTC().String(). Чтобы получить расширения файла, используйте filepath.Ext().
Вернуть результат конвертации строки.
Там, где это необходимо, обработайте возможные ошибки. Статус при возникновении ошибок http.StatusInternalServerError.
*/
import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"final6/internal/service"
)

// Хеndлер для корневого эндпоинта "/"
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	// Отдаём index.html из корня проекта
	http.ServeFile(w, r, "index.html")
}

// Хендлер для эндпоинта "/upload"
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// Парсим multipart форму
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, "Error parsing form", http.StatusInternalServerError)
		return
	}
	// Получаем файл из формы. Поддерживаем имена поля "file" и "myFile" (index.html использует myFile).
	// Попытка получить с именем "file"
	f, header, err := r.FormFile("file")
	if err != nil {
		// Попытка получить с именем "myFile"
		f, header, err = r.FormFile("myFile")
		if err != nil {
			http.Error(w, "Error retrieving file", http.StatusInternalServerError)
			return
		}
	}
	// Обёртка для закрытия
	defer f.Close()
	// Читаем данные из файла
	fileBytes, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}
	// Передаем данные в функцию автоопределения из пакета service
	convertedContent, err := service.ConvertMorse(string(fileBytes))
	if err != nil {
		http.Error(w, "Error converting content", http.StatusInternalServerError)
		return
	}
	// Создаем локальный файл
	// Форматируем timestamp в безопасный для имени файла вид (без двоеточий и пробелов)
	timestamp := time.Now().UTC().Format("20060102T150405Z")
	// Получаем расширение из имени присланного файла, если есть
	ext := ""
	if header != nil {
		ext = filepath.Ext(header.Filename)
	}
	if ext == "" {
		ext = ".txt"
	}
	localFileName := "converted_" + timestamp + ext

	// Пытаемся создать файл в рабочей директории.
	localFile, err := os.Create(localFileName)
	if err != nil {
		// fallback в temp dir
		localFile, err = os.CreateTemp("", "converted_*"+ext)
		if err != nil {
			http.Error(w, "Error creating local file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		// Обновляем localFileName на фактическое имя во временной директории
		localFileName = localFile.Name()
	}
	defer localFile.Close()
	// Записываем в локальный файл результат конвертации строки
	_, err = localFile.WriteString(convertedContent)
	if err != nil {
		http.Error(w, "Error writing to local file", http.StatusInternalServerError)
		return
	}
	// Возвращаем результат конвертации строки
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(convertedContent))
}
