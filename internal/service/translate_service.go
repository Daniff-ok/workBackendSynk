package service

import (
	"log/slog"
	"rndmBackend/internal/domain"
	"rndmBackend/internal/gateway"
)

type TranslateService struct{
	gate *gateway.TranslateGateway
}

func NewTranslateService(gate *gateway.TranslateGateway) *TranslateService {
	return &TranslateService{gate}
}

func (s *TranslateService) GetTranslate(text []string, lang string) (domain.TranslateResponce, error) {
	translatedText, err := s.gate.RequestTranslate(text, lang)
	if err != nil {
		return domain.TranslateResponce{}, err
	}
	
	slog.Debug("Responce struct", "array", translatedText)
	tranaltedResponce := domain.TranslateResponce{};
	for _, textLine := range translatedText {
		tranaltedResponce.Results = append(tranaltedResponce.Results, domain.TranslateText{Text: textLine, Source: ""})
	}

	return tranaltedResponce, nil
}