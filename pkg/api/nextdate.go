package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

// NextDate вычисляет следующую дату задачи на основе правила повторения.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("empty repeat")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")
	nowMidnight, _ := time.Parse(dateFormat, now.Format(dateFormat))

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("invalid format")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days > 400 || days < 1 {
			return "", errors.New("invalid interval")
		}
		for {
			date = date.AddDate(0, 0, days)
			if date.After(nowMidnight) {
				break
			}
		}
	case "y":
		if len(parts) != 1 {
			return "", errors.New("invalid format")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if date.After(nowMidnight) {
				break
			}
		}
	default:
		return "", errors.New("unsupported format")
	}

	return date.Format(dateFormat), nil
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	now := time.Now()
	if nowStr != "" {
		var err error
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, "invalid now", http.StatusBadRequest)
			return
		}
	}

	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := w.Write([]byte(nextDate)); err != nil {
		log.Printf("Ошибка записи ответа: %v", err)
	}
}
