package iowriter

type JsonWriter struct {
}

type MDWriter struct {
}

func NewJsonWriter() *JsonWriter {
	return &JsonWriter{}
}

func NewMDWriter() *MDWriter {
	return &MDWriter{}
}
