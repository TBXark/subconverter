package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tbxark-arc/subconverter/converter"
)

func NewEngine() *gin.Engine {
	engine := gin.Default()
	convert := converter.NewConverter()
	engine.GET("/sub", func(ctx *gin.Context) {
		var params converter.ConvertParams
		err := ctx.ShouldBindQuery(&params)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		res, err := convert.Convert(&params)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.String(http.StatusOK, res)
	})
	return engine
}

func Handler(w http.ResponseWriter, r *http.Request) {
	engine := NewEngine()
	engine.Handler().ServeHTTP(w, r)
}
