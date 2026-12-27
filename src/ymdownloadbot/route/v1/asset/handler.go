package asset

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func DIProvide() *Handler {
	return NewHandler()
}
