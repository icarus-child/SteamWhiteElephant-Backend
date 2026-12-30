package router

import (
	"log"

	"main/db"

	"github.com/gin-gonic/gin"
)

type playerIdRequest struct {
	PlayerID string `json:"playerId"`
}

func removePlayer(ctx *gin.Context) {
	var req playerIdRequest
	if err := ctx.BindJSON(&req); err != nil {
		log.Println(err.Error())
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := db.RemovePlayer(ctx.Request.Context(), req.PlayerID)
	if err != nil {
		log.Println(err.Error())
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{"error": nil})
}

func setAsHost(ctx *gin.Context) {
	var req playerIdRequest
	if err := ctx.BindJSON(&req); err != nil {
		log.Println(err.Error())
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := db.SetAsHost(ctx.Request.Context(), req.PlayerID)
	if err != nil {
		log.Println(err.Error())
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{"error": nil})
}

func deleteRoom(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		ctx.JSON(400, gin.H{"error": "missing room id"})
		return
	}

	err := db.DeleteRoom(ctx.Request.Context(), id)
	if err != nil {
		log.Println(err.Error())
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{"error": nil})
}