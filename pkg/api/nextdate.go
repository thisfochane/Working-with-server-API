package api

import (
	"fmt"
	"go_final_project/pkg/constants"
	"go_final_project/pkg/db"
	"log"
	"net/http"
	"time"
)

func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if dateStr == "" {
		http.Error(w, "missing parameter: date", http.StatusBadRequest)
		return
	}
	if repeat == "" {
		http.Error(w, "missing parameter: repeat", http.StatusBadRequest)
		return
	}

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(constants.DateFormat, nowStr)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid now parameter: %v", err), http.StatusBadRequest)
			return
		}
	}

	nextDate, err := db.NextDate(now, dateStr, repeat)
	if err != nil {
		log.Printf("error calculating next date (now=%s, date=%s, repeat=%s): %v", now.Format(constants.DateFormat), dateStr, repeat, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	fmt.Fprint(w, nextDate)
}
