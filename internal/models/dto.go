package models

type TestResponse struct {
	Text string `json:"text"`
}

type TestRequest struct {
	RequestText string `json:"request_text"`
}

type TranslateRequest struct {
	SourceText string `json:"source_text"`
	SourceLang string `json:"source_lang"`
	TargeLang  string `json:"target_lang"`
	Mode       string `json:"mode"`
}
