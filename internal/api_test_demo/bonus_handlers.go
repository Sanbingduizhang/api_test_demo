package api_test_demo

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const cartUnitPriceCents = 1250

// weeklyTargets 保存本周 7 天的目标分值。
var weeklyTargets = [7]int{120, 130, 140, 150, 160, 170, 180}

// cart 汇总购物车结算金额。
func cart(c *gin.Context) {
	type cartLine struct {
		ItemID   int `json:"itemId" binding:"min=1"`
		Quantity int `json:"quantity" binding:"min=1,max=100"`
	}
	var input struct {
		Lines []cartLine `json:"lines" binding:"required,min=1,max=10,dive"`
	}
	if !bindJSON(c, &input) {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "lines 须包含 1 至 10 条明细，每条 itemId 为正整数且 quantity 为 1 至 100", Err: "invalid_request"})
		return
	}
	total := 0
	for _, line := range input.Lines {
		if line.ItemID > itemCount {
			itemNotFound(c)
			return
		}
		total += line.Quantity * cartUnitPriceCents
	}
	c.JSON(http.StatusOK, response{Message: "结算成功", Data: gin.H{"totalCents": total}})
}

// stats 汇总前 window 个测试项的 ID 之和。
func stats(c *gin.Context) {
	var query struct {
		Window [1]int `form:"window,default=10" binding:"dive,min=1,max=25"`
	}
	if err := c.ShouldBind(&query); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "window 须为 1 至 25 的整数，且只能传一次", Err: "invalid_request"})
		return
	}
	window := query.Window[0]
	sum := window * (window + 1) / 2
	c.JSON(http.StatusOK, response{Message: "汇总成功", Data: gin.H{"window": window, "sum": sum}})
}

// week 查询本周某一天的目标分值。
func week(c *gin.Context) {
	var query struct {
		Day [1]int `form:"day,default=1" binding:"dive,min=1,max=8"`
	}
	if err := c.ShouldBind(&query); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "day 须为 1 至 8 的整数，且只能传一次", Err: "invalid_request"})
		return
	}
	day := query.Day[0]
	target := weeklyTargets[day-1]
	c.JSON(http.StatusOK, response{Message: "查询成功", Data: gin.H{"day": day, "target": target}})
}