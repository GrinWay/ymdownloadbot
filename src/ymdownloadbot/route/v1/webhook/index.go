package webhook

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"ymdownloadbot/contextaware"
	"ymdownloadbot/llm"
	"ymdownloadbot/secure"
	t "ymdownloadbot/translate"
	"ymdownloadbot/types"

	"github.com/jackc/pgx/v5"
)

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			fmt.Println(err)
		}
	}()

	var vkCallback types.VKCallback
	if err := json.NewDecoder(r.Body).Decode(&vkCallback); err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "text/plain")

	if types.CONFIRMATION == vkCallback.Type {
		_, _ = w.Write([]byte(h.env.VkConfirmationCode))
		return
	}

	writeOK(w)

	if types.MESSAGE_NEW != vkCallback.Type {
		return
	}
	if !hmac.Equal(
		[]byte(vkCallback.Secret),
		[]byte(h.env.VkSecret),
	) {
		return
	}
	if vkCallback.GroupId != h.env.VkGroupId {
		return
	}
	if vkCallback.EventId == "" {
		return
	}

	isNew, err := h.repository.NewVKCallbackEvent(
		h.ctx,
		vkCallback.EventId,
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	if !isNew {
		return
	}

	// Используем rootCtx, а не r.Context(): запрос VK уже завершится,
	// но обработка сообщения должна продолжиться.
	go h.processMessage(h.ctx, vkCallback)
}

func (h *Handler) processMessage(ctx context.Context, vkCallback types.VKCallback) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("VK message handler panic: %v", recovered)
		}
	}()

	vkUserId := vkCallback.Object.Message.FromID
	ctx = contextaware.SetVkUserId(ctx, vkUserId)

	userId, err := h.repository.GetUserIdByVkUserId(ctx, vkUserId)
	if errors.Is(pgx.ErrNoRows, err) {
		if err := h.repository.NewUser(ctx, vkUserId); err != nil {
			return
		}
		userId, err = h.repository.GetUserIdByVkUserId(ctx, vkUserId)
	}
	if err != nil {
		return
	}

	userLLMToken, err := h.repository.GetUserLLMToken(ctx, userId)
	if errors.Is(pgx.ErrNoRows, err) {
		if err := h.tryCreateNewUserLLMTokenFromConversation(ctx, vkCallback); err != nil {
			switch {
			case errors.Is(err, llm.InvalidLLMTokenErr) ||
				errors.Is(err, llm.LLMTokenMissErr):
				h.bot.Answer(ctx, vkUserId, err.Error())
			default:
				fmt.Println(err)
				h.bot.Answer(ctx, vkUserId, llm.SomethingWentWrongErr.Error())
			}
		} else {
			h.bot.Answer(ctx, vkUserId, t.LLMTokenSuccessfullySaved)
		}
		return
	}
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(userLLMToken.TokenEncrypted) == 0 {
		h.bot.Answer(ctx, vkUserId, llm.LLMTokenMissErr.Error())
		return
	}

	rawLLMToken, err := secure.Decrypt(
		userLLMToken.TokenEncrypted,
		[]byte(h.env.LLMSecureSecret),
	)
	if err != nil {
		h.bot.Answer(ctx, vkUserId, llm.SomethingWentWrongErr.Error())
		return
	}

	if err := h.llm.IsValidToken(ctx, rawLLMToken); err != nil {
		h.bot.Answer(ctx, vkUserId, err.Error())
		return
	}

	h.agentAnswer(ctx, rawLLMToken, vkCallback)
}

func (h *Handler) agentAnswer(ctx context.Context, rawLLMToken string, vkCallback types.VKCallback) {
	answer, err := h.agent.Run(
		ctx,
		h.env.LLMSysPrompt,
		vkCallback.Object.Message.Text,
		rawLLMToken,
	)
	if err != nil {
		fmt.Println(err)
		h.bot.Answer(
			ctx,
			vkCallback.Object.Message.FromID,
			llm.SomethingWentWrongErr.Error(),
		)
		return
	}

	h.bot.Answer(
		ctx,
		vkCallback.Object.Message.FromID,
		answer,
	)
}

func (h *Handler) tryCreateNewUserLLMTokenFromConversation(
	ctx context.Context,
	vkCallback types.VKCallback,
) error {
	rawLLMToken := strings.TrimSpace(vkCallback.Object.Message.Text)

	if rawLLMToken == "" {
		return llm.LLMTokenMissErr
	}

	if err := h.llm.IsValidToken(ctx, rawLLMToken); err != nil {
		return llm.InvalidLLMTokenErr
	}

	vkUserId := vkCallback.Object.Message.FromID
	if err := h.repository.NewUserLLMToken(ctx, vkUserId, rawLLMToken); err != nil {
		return err
	}

	return nil
}

func writeOK(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
