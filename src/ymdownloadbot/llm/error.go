package llm

import "errors"

var LLMTokenMissErr = errors.New("вам нужно 1 раз предоставить token, он сохранится и вы получите доступ к общению")
var InvalidLLMTokenErr = errors.New("неправильный llm token")
var SomethingWentWrongErr = errors.New("что-то пошло не так")
