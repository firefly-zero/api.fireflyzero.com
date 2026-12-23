package installer

import (
	_ "embed"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/orsinium-labs/josh"
)

func NewRouter() josh.Router {
	devices := newDevices()
	return josh.Router{
		"/upload/{id}":   {POST: handleFileUpload(devices)},
		"/download/{id}": {GET: handleFileDownload(devices)},
	}
}

// POST /upload/{id}
//
// Upload a ROM archive from client to server and then to the connected device.
func handleFileUpload(devices Devices) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger := josh.Must(josh.GetSingleton[*slog.Logger](r))

		if r.ContentLength < 0 {
			sendError(w, "Content-Length is required")
			return
		}
		if r.ContentLength <= 20 {
			sendError(w, "the file is too small")
			return
		}
		if r.ContentLength > 64*mb {
			sendError(w, "ROM is too big")
			return
		}

		// Find an open device connection by the given ID.
		rawID := r.PathValue("id")
		id64, err := strconv.ParseUint(rawID, 10, 32)
		if err != nil {
			sendError(w, "invalid session ID")
			return
		}
		id := uint32(id64)
		device, found := devices.pop(id)
		if !found {
			sendError(w, "no connected device with the given session ID")
			return
		}

		defer func() {
			_ = r.Body.Close()
		}()
		rom, err := readROM(r.Body)
		if err != nil {
			sendError(w, err.Error())
			logger.Warn("failed to read ROM", "error", err)
			return
		}

		err = device.writeROM(rom)
		if err != nil {
			sendError(w, "failed to send file to the device")
			logger.Warn("send to the device", "error", err)
			return
		}
	}
}

// GET /download/{id}
//
// Download file from server to the connected client (device).
func handleFileDownload(devices Devices) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rawID := r.PathValue("id")
		id64, err := strconv.ParseUint(rawID, 10, 32)
		if err != nil {
			sendError(w, "invalid session ID")
			return
		}
		if id64 >= 100_000_000 {
			sendError(w, "invalid session ID")
			return
		}
		id := uint32(id64)

		// Register the device connection by its ID.
		done := make(chan struct{})
		devices.add(id, DeviceConn{
			w:    w,
			done: done,
		})

		// Exit if the connection is used or if it timed out.
		select {
		case <-time.After(10 * time.Minute):
		case <-done:
		}
	}
}

func sendError(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusBadRequest)
	_, _ = w.Write([]byte(msg))
}
