package types

type VKCallback struct {
	Type    string           `json:"type"`
	EventId string           `json:"event_id"`
	Secret  string           `json:"secret"`
	Object  vkCallbackObject `json:"object"`
	GroupId int64            `json:"group_id"`
}

type message struct {
	ID     int64  `json:"id"`
	FromID int64  `json:"from_id"`
	Text   string `json:"text"`
}

type vkCallbackObject struct {
	Message message `json:"message"`
}
