package sendmessage

import (
	"context"
	"log/slog"
	"net/http"

	resp "producer/internal/lib/api/response"
	sl "producer/internal/lib/logger"
	model "producer/internal/models/msg_model"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator"
)

type Request struct {
	Email       string `json:"email" validate:"required,email"`
	MessageText string `json:"messageText" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Subject     string `json:"subject,omitempty"`
}

type Response struct {
	resp.Response
	Status string `json:"status"`
}

type MSGSender interface {
	SendMessage(ctx context.Context, msg model.EmailMessage) error
}

func New(log *slog.Logger, urlSaver MSGSender) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.send-message.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request

		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			log.Error("Failed to decode request body", sl.Err(err))

			render.JSON(w, r, resp.Error("Failed to decode request"))

			return
		}

		log.Info("Request body decoded", slog.Any("request", req))

		if err := validator.New().Struct(req); err != nil {
			validateErr := err.(validator.ValidationErrors)

			log.Error("Invalid request", sl.Err(err))

			render.JSON(w, r, resp.ValidationError(validateErr))

			return
		}

		msg := model.EmailMessage{
			Email:       req.Email,
			Name:        req.Name,
			MessageText: req.MessageText,
			Subject:     req.Subject,
		}

		err = urlSaver.SendMessage(r.Context(), msg)
		if err != nil {
			log.Error("failed to send message", sl.Err(err))

			render.JSON(w, r, resp.Error("Failed to send message"))

			return
		}

		log.Info("message sent successfully")

		ResponseOK(w, r)
	}
}

func ResponseOK(w http.ResponseWriter, r *http.Request) {
	render.JSON(w, r, Response{
		Response: resp.OK(),
		Status:   "ok",
	})
}
