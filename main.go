package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

const dbFile = "notes.db"

type NoteResponse struct {
	ID            string `json:"id"`
	TitleUser     string `json:"title_user"`
	Content       string `json:"content"`
	FormattedDate string `json:"formatted_date"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("Ошибка кодирования JSON: %v", err)
	}
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("Необработанное исключение: %v", rec)
				writeJSON(w, http.StatusInternalServerError, ErrorResponse{
					Error: "Внутренняя ошибка сервера",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func notesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "Метод не поддерживается. Используйте GET",
		})
		return
	}

	var filterUserID *int
	query := r.URL.Query()
	for key, values := range query {
		if key != "user_id" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error: fmt.Sprintf("Неизвестный параметр запроса: '%s'", key),
			})
			return
		}
		if len(values) != 1 || values[0] == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error: "Некорректное значение параметра 'user_id'",
			})
			return
		}
		parsedID, err := strconv.Atoi(values[0])
		if err != nil || parsedID <= 0 {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error: "Параметр 'user_id' должен быть положительным целым числом",
			})
			return
		}
		filterUserID = &parsedID
	}

	if _, err := os.Stat(dbFile); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "Ошибка подключения к базе данных",
		})
		return
	}

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "Ошибка подключения к базе данных",
		})
		return
	}
	defer db.Close()

	if err := db.PingContext(r.Context()); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "Ошибка подключения к базе данных",
		})
		return
	}

	sqlQuery := `
		SELECT n.id, n.title, u.login, n.content, n.created_at
		FROM notes n
		INNER JOIN users u ON n.id_user = u.id`

	var args []any
	if filterUserID != nil {
		sqlQuery += " WHERE n.id_user = ?"
		args = append(args, *filterUserID)
	}
	sqlQuery += " ORDER BY n.id;"

	rows, err := db.QueryContext(r.Context(), sqlQuery, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "Ошибка подключения к базе данных",
		})
		return
	}
	defer rows.Close()

	notes := make([]NoteResponse, 0)

	for rows.Next() {
		var id, title, login, content, rawDate string
		if err := rows.Scan(&id, &title, &login, &content, &rawDate); err != nil {
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{
				Error: "Ошибка обработки данных из базы данных",
			})
			return
		}

		formattedDate := rawDate
		if t, err := time.Parse("2006-01-02", rawDate); err == nil {
			formattedDate = t.Format("02.01.2006")
		}

		notes = append(notes, NoteResponse{
			ID:            id,
			TitleUser:     fmt.Sprintf("%s - %s", title, login),
			Content:       content,
			FormattedDate: formattedDate,
		})
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "Ошибка чтения данных из базы данных",
		})
		return
	}

	writeJSON(w, http.StatusOK, notes)
}

func initDatabase() error {
	sqlBytes, err := os.ReadFile("init_db.sql")
	if err != nil {
		return fmt.Errorf("не удалось прочитать init_db.sql: %w", err)
	}

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(string(sqlBytes))
	return err
}

func main() {
	initFlag := flag.Bool("init", false, "Инициализировать базу данных из init_db.sql")
	flag.Parse()

	if *initFlag {
		if err := initDatabase(); err != nil {
			log.Fatalf("Ошибка инициализации БД: %v", err)
		}
		log.Println("База данных notes.db успешно создана и заполнена тестовыми данными.")
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Маршрут не найден"})
			return
		}
		http.Redirect(w, r, "/api/notes", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/api/notes", notesHandler)
	mux.HandleFunc("/notes", notesHandler)

	addr := ":5000"
	log.Printf("Сервер запущен на http://localhost%s", addr)
	if err := http.ListenAndServe(addr, recoverMiddleware(mux)); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}