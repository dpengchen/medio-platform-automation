package test

import (
	"log"
	"media-platfrom-automation/services"
	"testing"
)

func TestSearchKeywordGetCustomer(t *testing.T) {
	tikTokService := services.TikTokService{}
	err := tikTokService.SearchKeywordGetCustomer(services.SearchForm{
		Keywords: "景怡苑",
	})
	if err != nil {
		log.Panicln(err.Error())
	}
}
