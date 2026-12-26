package agent

import "net/http"

type llmTokenReqProcessor string

func (l llmTokenReqProcessor) ProcessRequest(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+string(l))
}
