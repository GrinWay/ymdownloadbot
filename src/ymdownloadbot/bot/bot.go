package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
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
	data := url.Values{}
	data.Set("access_token", env.V.VkAccessToken)
	data.Set("v", env.V.VkApiVersion)
	data.Set("peer_id", fmt.Sprint(toId))

	// Without Sign Bit And With Zero Place
	maxInt32PositiveNumber := int32(1<<31 - 1)

	// range [1-max)
	data.Set("random_id", fmt.Sprint(rand.Int32N(maxInt32PositiveNumber)+1))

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
	defer func() {
		err := resp.Body.Close()
		if err != nil {
			fmt.Println(err)
		}
	}()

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
