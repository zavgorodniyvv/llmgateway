package httpserver

type TestResponse struct {
	Text string `json:"text"`
}

type TestRequest struct {
	RequestText string `json:"request_text"`
}
