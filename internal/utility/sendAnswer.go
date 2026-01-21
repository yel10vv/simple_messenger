package utility

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

func SendData(ctx context.Context, w http.ResponseWriter, data any) {
	slog.InfoContext(ctx, "send data")

	resp, err := json.Marshal(data)
	if err != nil {
		SendError(w, http.StatusInternalServerError, "")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(resp)
	if err != nil {
		slog.ErrorContext(ctx, "send data "+err.Error(),
			"data", data)
	}
}
