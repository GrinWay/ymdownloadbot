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
	"ymdownloadbot/agent"
	"ymdownloadbot/bot"
	"ymdownloadbot/contextaware"
	"ymdownloadbot/env"
	"ymdownloadbot/llm"
	"ymdownloadbot/repo"
	"ymdownloadbot/secure"
	t "ymdownloadbot/translate"
	"ymdownloadbot/types"

	"github.com/jackc/pgx/v5"
)

func Webhook(ctx context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var vkCallback types.VKCallback
		if err := json.NewDecoder(r.Body).Decode(&vkCallback); err != nil {
			fmt.Println(err)
			return
		}

		w.Header().Set("Content-Type", "text/plain")

		if types.CONFIRMATION == vkCallback.Type {
			w.Write([]byte(env.V.VkConfirmationCode))
			return
		}

		writeOK(w)

		if types.MESSAGE_NEW != vkCallback.Type {
			return
		}
		if !hmac.Equal(
			[]byte(vkCallback.Secret),
			[]byte(env.V.VkSecret),
		) {
			return
		}
		if vkCallback.GroupId != env.V.VkGroupId {
			return
		}
		if "" == vkCallback.EventId {
			return
		}

		isNew, err := repo.NewVKCallbackEvent(
			ctx,
			vkCallback.EventId,
		)
		if err != nil {
			fmt.Println(err)
			return
		}
		if !isNew {
			return
		}

		go processMessage(ctx, vkCallback)
	}
}

func processMessage(ctx context.Context, vkCallback types.VKCallback) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("VK message handler panic: %v", recovered)
		}
	}()

	vkUserId := vkCallback.Object.Message.FromID
	ctx = contextaware.SetVkUserId(ctx, vkUserId)

	userId, err := repo.GetUserIdByVkUserId(ctx, vkUserId)
	if errors.Is(pgx.ErrNoRows, err) {
		if err := repo.NewUser(ctx, vkUserId); err != nil {
			return
		}
		userId, err = repo.GetUserIdByVkUserId(ctx, vkUserId)
	}
	if err != nil {
		return
	}

	userLLMToken, err := repo.GetUserLLMToken(ctx, userId)
	if errors.Is(pgx.ErrNoRows, err) {
		if err := tryCreateNewUserLLMTokenFromConversation(ctx, vkCallback); err != nil {
			switch {
			case errors.Is(err, llm.InvalidLLMTokenErr) ||
				errors.Is(err, llm.LLMTokenMissErr):
				bot.Answer(
					ctx,
					vkUserId,
					err.Error(),
				)
			default:
				fmt.Println(err)
				bot.Answer(
					ctx,
					vkUserId,
					llm.SomethingWentWrongErr.Error(),
				)
			}
		} else {
			bot.Answer(
				ctx,
				vkUserId,
				t.LLMTokenSuccessfullySaved,
			)
		}
		return
	}
	if err != nil {
		fmt.Println(err)
		return
	}

	if 0 == len(userLLMToken.TokenEncrypted) {
		bot.Answer(
			ctx,
			vkUserId,
			llm.LLMTokenMissErr.Error(),
		)
		return
	}

	rawLLMToken, err := secure.Decrypt(
		userLLMToken.TokenEncrypted,
		[]byte(env.V.LLMSecureSecret),
	)
	if err != nil {
		bot.Answer(
			ctx,
			vkUserId,
			llm.SomethingWentWrongErr.Error(),
		)
		return
	}

	if err := llm.IsValidToken(rawLLMToken); err != nil {
		bot.Answer(
			ctx,
			vkUserId,
			err.Error(),
		)
		return
	}

	agentAnswer(ctx, rawLLMToken, vkCallback)
}

func agentAnswer(ctx context.Context, rawLLMToken string, vkCallback types.VKCallback) {
	agentAnswer, err := agent.Run(
		ctx,
		env.V.LLMSysPrompt,
		vkCallback.Object.Message.Text,
		rawLLMToken,
	)

	if err != nil {
		fmt.Println(err)
		bot.Answer(
			ctx,
			vkCallback.Object.Message.FromID,
			llm.SomethingWentWrongErr.Error(),
		)
		return
	}

	bot.Answer(
		ctx,
		vkCallback.Object.Message.FromID,
		agentAnswer,
	)
}

func tryCreateNewUserLLMTokenFromConversation(ctx context.Context, vkCallback types.VKCallback) error {
	rawLLMToken := strings.TrimSpace(vkCallback.Object.Message.Text)

	if "" == rawLLMToken {
		return llm.LLMTokenMissErr
	}

	if err := llm.IsValidToken(rawLLMToken); err != nil {
		return llm.InvalidLLMTokenErr
	}

	vkUserId := vkCallback.Object.Message.FromID
	if err := repo.NewUserLLMToken(ctx, vkUserId, rawLLMToken); err != nil {
		return err
	}

	return nil
}

func writeOK(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
