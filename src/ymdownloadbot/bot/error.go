package bot

import "fmt"

var vkApiErrFormat = "VK API error %d: %s"
var vkBotEmptyResultErr = fmt.Errorf("VK API returned empty response")
