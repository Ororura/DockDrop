package qr

import "github.com/skip2/go-qrcode"

type Service struct{}

func NewService() Service {
	return Service{}
}

func (Service) PNG(content string, size int) ([]byte, error) {
	if size <= 0 {
		size = 256
	}
	return qrcode.Encode(content, qrcode.Medium, size)
}
