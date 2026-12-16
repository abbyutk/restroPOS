package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

func addDish(context *gin.Context){
	parsedPrice, parsedPriceErr = strconv.ParseFloat(context.PostForm("price"), 64)
	if parsedPriceErr != nil{
		response.Error(context, 400, "Please enter a valid price.", nil)
		return
	}
	models.Dish := models.Dish{
		Id : context.PostForm("id"),
		RestaurantId : context.PostForm("restaurant_id"),
		CategoryId : context.PostForm("category_id"),
		Name : context.PostForm("name"),
		Description : context.PostForm("description"),
		Price : ,
		ImageURL : context.PostForm("image_url"),
		DietaryTags : context.PostForm("dietary_tags"),
		IsAvailable : context.PostForm("is_available"),
		CreatedBy : context.PostForm("created_by"),
		CreatedAt : context.PostForm("created_at"),
		UpdatedAt : context.PostForm("updated_at"),
	}
}