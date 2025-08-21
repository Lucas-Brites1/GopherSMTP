package models

type HeaderType int

const (
	FROM HeaderType = iota
	TO
	CC
	BCC
	SUBJECT
	BODY
)

type Header_t struct {
	Type  HeaderType
	Value string
}

type Email_t struct {
	Headers map[HeaderType][]string
}

func NewEmail() *Email_t {
	return &Email_t{
		Headers: make(map[HeaderType][]string),
	}
}

func (e *Email_t) AddHeader(headerType HeaderType, value string) {
	e.Headers[headerType] = append(e.Headers[headerType], value)
}

func (e *Email_t) SetHeader(headerType HeaderType, values ...string) {
	e.Headers[headerType] = values
}

func (e *Email_t) GetHeader(headerType HeaderType) []string {
	return e.Headers[headerType]
}

func (e *Email_t) GetFirstHeader(headerType HeaderType) string {
	if values := e.Headers[headerType]; len(values) > 0 {
		return values[0]
	}
	return ""
}

func (e *Email_t) AppendTo(headerType HeaderType, slicePtr *[]string) {
	headerValue := e.GetHeader(headerType)
	if len(headerValue) == 0 {
		return
	}

	for _, v := range headerValue {
		if v != "" {
			*slicePtr = append(*slicePtr, v)
		}
	}
}
