package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	chat "golang-basic-design/lambda"
)

func main() {
	lambda.Start(chat.Handler)
	//e := echo.New()
	//e.Use(middleware.Logger())
	//e.Use(middleware.Recover())
	//
	//p := prometheus.NewPrometheus("echo", nil)
	//p.Use(e)
	//
	//e.GET("/", func(c echo.Context) error {
	//	return index(c)
	//})
	//e.Logger.Fatal(e.Start(":8080"))
}

//func index(c echo.Context) error {
//	return c.String(http.StatusOK, "response code is 200! ")
//}
