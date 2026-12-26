package types

type BotResponseError struct {
	Code int    `json:"error_code"`
	Msg  string `json:"error_msg"`
}

type BotAnswer struct {
	Response *int64            `json:"response"`
	Error    *BotResponseError `json:"error"`
}
