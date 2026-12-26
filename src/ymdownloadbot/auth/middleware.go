package auth

import (
	"context"
	"net/http"
	"ymdownloadbot/client"
	"ymdownloadbot/env"
	"ymdownloadbot/repo"
)

func Middleware(ctx context.Context) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// todo current where to get llm token
			vkUserId := "1"

			userId, err := repo.GetUserIdByVkUserId(vkUserId)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			userToken, err := repo.GetUserToken(userId)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			LLMToken := string(userToken.TokenHash)

			if "" == LLMToken {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			if IsAuth(LLMToken) {
				next.ServeHTTP(w, r)
				return
			}

			authReq, err := http.NewRequestWithContext(
				ctx,
				http.MethodGet,
				env.V.LLMApiURI.JoinPath("/models").String(),
				http.NoBody,
			)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			authReq.Header.Set("Authorization", LLMToken)
			resp, err := client.LLM.Do(authReq)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			defer resp.Body.Close()

			if http.StatusOK != resp.StatusCode {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			SetAuth(LLMToken)

			next.ServeHTTP(w, r)
		})
	}
}
