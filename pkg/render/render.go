package render

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

func JSON(w http.ResponseWriter, r *http.Request, v interface{}) {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(v); err != nil {
		slog.Error("renderJSON encode error: %v\n", slog.Any("err", err))
	}
}

func DecodeJSON(r io.Reader, v interface{}) error {
	if r == nil {
		return errors.New("nil reader")
	}

	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		return err
	}

	if dec.More() {
		return errors.New("request body must contain only one JSON object")
	}

	return nil
}