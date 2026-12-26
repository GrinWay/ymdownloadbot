package bot

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"ymdownloadbot/client"
	"ymdownloadbot/env"
	"ymdownloadbot/types"
)

func Answer(
	ctx context.Context,
	toId int64,
	message string,
) {
	randomId, err := rand.Int(
		rand.Reader,
		big.NewInt(1<<31-1),
	)
	if err != nil {
		fmt.Println(err)
	}

	randomId.Add(randomId, big.NewInt(1))

	data := url.Values{}
	data.Set("access_token", env.V.VkAccessToken)
	data.Set("v", env.V.VkApiVersion)
	data.Set("peer_id", fmt.Sprint(toId))
	data.Set("random_id", randomId.String())
	data.Set("message", message)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		env.V.VkBotApiURL.JoinPath("messages.send").String(),
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		fmt.Println(err)
	}

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	resp, err := client.VkBot.Do(req)
	if err != nil {
		fmt.Println(err)
	}
	defer resp.Body.Close()

	var botAnswer types.BotAnswer

	if err := json.NewDecoder(resp.Body).Decode(&botAnswer); err != nil {
		fmt.Println(err)
	}

	if botAnswer.Error != nil {
		fmt.Println(fmt.Errorf(vkApiErrFormat, botAnswer.Error.Code, botAnswer.Error.Msg))
	}

	if botAnswer.Response == nil {
		fmt.Println(vkBotEmptyResultErr)
	}
}
