package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	urlMap = map[string]string{}
)

const (
	charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var (
	KEYLENGTH = 6
	PORT      = "8080"
	PROM_PORT = "8081"
)

func main() {

	log.SetFlags(log.Lshortfile)

	go run_prometheus()

	r := gin.Default()
	r.POST("/", shortenUrl)
	r.GET("/short/:shortKey", redirectUrl)

	log.Println(r.Run(":" + PORT))
}

func shortenUrl(ctx *gin.Context) {
	url := ctx.PostForm("url")
	if url == "" {
		ctx.String(http.StatusBadRequest, "url to be shortened is empty...")
		return
	}

	shortKey := uniqueString()
	urlMap[shortKey] = url
	counter.Inc()
	ctx.JSON(http.StatusOK, gin.H{
		"short_url": "http://localhost:8080/short/" + shortKey,
	})

}

func redirectUrl(ctx *gin.Context) {

	shortKey, ok := ctx.Params.Get("shortKey")
	if !ok {
		ctx.String(http.StatusBadRequest, "short is empty")
		return
	}

	url, ok := urlMap[shortKey]
	if !ok {
		ctx.String(http.StatusBadRequest, "short key is invalid")
		return
	}

	http.Redirect(ctx.Writer, ctx.Request, url, http.StatusMovedPermanently)
}

func uniqueString() string {

	rand.Seed(time.Now().UnixNano())
	shortKey := make([]byte, KEYLENGTH)
	for i := range shortKey {
		shortKey[i] = charset[rand.Intn(len(charset))]
	}
	return string(shortKey)
}

func getDomain() {

	inputURL := "https://www.youtube.com/watch?v=4Fh7Tylyu0s"
	parsedURL, err := url.Parse(inputURL)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return
	}
	domain := parsedURL.Hostname()
	fmt.Println("Domain:", domain)

}
