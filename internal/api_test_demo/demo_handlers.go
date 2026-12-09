package api_test_demo

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func itemNotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, response{Code: 1003, Message: "测试项不存在", Err: "item_not_found"})
}

func getItem(c *gin.Context) {
	var path struct {
		ID int `uri:"id" binding:"min=1"`
	}
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "id 须为正整数", Err: "invalid_request"})
		return
	}
	if path.ID > itemCount {
		itemNotFound(c)
		return
	}
	c.JSON(http.StatusOK, response{Message: "查询成功", Data: demoItem(path.ID)})
}

func quote(c *gin.Context) {
	const unitPriceCents = 1250
	var input struct {
		ItemID   int `json:"itemId" binding:"min=1"`
		Quantity int `json:"quantity" binding:"min=1,max=100"`
	}
	if !bindJSON(c, &input) {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "itemId 须为正整数，quantity 须为 1 至 100 的整数", Err: "invalid_request"})
		return
	}
	if input.ItemID > itemCount {
		itemNotFound(c)
		return
	}
	c.JSON(http.StatusOK, response{Message: "试算成功", Data: gin.H{
		"itemId": input.ItemID, "quantity": input.Quantity,
		"unitPriceCents": unitPriceCents, "totalCents": input.Quantity * unitPriceCents,
	}})
}

func delay(c *gin.Context) {
	var query struct {
		DelayMs [1]int `form:"delayMs,default=2000" binding:"dive,min=1,max=30000"`
	}
	if err := c.ShouldBind(&query); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "delayMs 须为 1 至 30000 的整数，且只能传一次", Err: "invalid_request"})
		return
	}
	ms := query.DelayMs[0]
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-c.Request.Context().Done():
		return
	case <-timer.C:
		c.JSON(http.StatusOK, response{Message: "等待完成", Data: gin.H{"delayMs": ms}})
	}
}

func resolveItems(c *gin.Context) {
	var input struct {
		IDs []int `json:"ids" binding:"required,min=1,max=25,dive,min=1"`
	}
	if !bindJSON(c, &input) {
		c.JSON(http.StatusBadRequest, response{Code: 1001, Message: "ids 须包含 1 至 25 个正整数", Err: "invalid_request"})
		return
	}
	items := make([]item, 0, len(input.IDs))
	for _, id := range input.IDs {
		if id > itemCount {
			itemNotFound(c)
			return
		}
		items = append(items, demoItem(id))
	}
	c.JSON(http.StatusOK, response{Message: "查询成功", Data: items})
}
