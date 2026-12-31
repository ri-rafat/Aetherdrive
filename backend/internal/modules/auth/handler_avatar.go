package auth

import (
	"errors"
	"io"
	"net/http"
	"os"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/response"
)

func (h *Handler) GetAvatar(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	path, ct := h.svc.FindAvatar(id)
	if path == "" {
		response.Fail(w, http.StatusNotFound, "not_found", "no avatar for user")
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		response.Fail(w, http.StatusNotFound, "not_found", "no avatar for user")
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handler) UploadAvatar(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	req.Body = http.MaxBytesReader(w, req.Body, MaxAvatarBytes+64*1024)
	if err := req.ParseMultipartForm(MaxAvatarBytes); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			apierr.Write(w, apierr.New(http.StatusRequestEntityTooLarge, "too_large", "avatar must be 2 MB or smaller"))
			return
		}
		apierr.Write(w, apierr.BadRequest("bad_request", "invalid multipart form"))
		return
	}
	file, _, err := req.FormFile("file")
	if err != nil {
		apierr.Write(w, apierr.BadRequest("bad_request", "missing multipart field: file"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxAvatarBytes+1))
	if err != nil {
		apierr.Write(w, apierr.BadRequest("bad_request", "could not read uploaded file"))
		return
	}
	if len(data) > MaxAvatarBytes {
		apierr.Write(w, apierr.New(http.StatusRequestEntityTooLarge, "too_large", "avatar must be 2 MB or smaller"))
		return
	}
	res, err := h.svc.UploadAvatar(req.Context(), user, data, "")
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, res)
}

func (h *Handler) DeleteAvatar(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	if err := h.svc.DeleteAvatar(req.Context(), user, ""); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"has_avatar": false, "avatar_url": ""})
}

func (h *Handler) Privacy(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	payload, err := h.svc.Privacy(req.Context(), user.ID)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, payload)
}
