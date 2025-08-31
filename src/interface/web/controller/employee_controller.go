package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"employee_api/src/infrastructure/http"
	"employee_api/src/usecase"
)

type EmployeeController struct {
	create *usecase.EmployeeCreateUsecase
	get    *usecase.EmployeeGetUsecase
	update *usecase.EmployeeUpdateUsecase
	delete *usecase.EmployeeDeleteUsecase
	search *usecase.EmployeeSearchUsecase
}

func NewEmployeeController(
	c *usecase.EmployeeCreateUsecase,
	g *usecase.EmployeeGetUsecase,
	u *usecase.EmployeeUpdateUsecase,
	d *usecase.EmployeeDeleteUsecase,
	s *usecase.EmployeeSearchUsecase,
) *EmployeeController {
	return &EmployeeController{create: c, get: g, update: u, delete: d, search: s}
}

func (ctl *EmployeeController) Create(c *gin.Context) {
	var in usecase.EmployeeCreateIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"}); return
	}
	out, err := ctl.create.Do(c, in)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, out)
}

func (ctl *EmployeeController) Get(c *gin.Context) {
	id := c.Param("id")
	e, err := ctl.get.Do(c, id)
	if err != nil { c.JSON(http.StatusNotFound, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, httpx.ApplyMask(c, gin.H{
		"id": e.ID,
		"company_id": e.CompanyID,
		"name": e.Name,
		"email": e.Email,
		"phone": e.Phone,
	}))
}

func (ctl *EmployeeController) Update(c *gin.Context) {
	id := c.Param("id")
	var in usecase.EmployeeUpdateIn
	if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"}); return }
	in.ID = id
	if err := ctl.update.Do(c, in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.Status(http.StatusNoContent)
}

func (ctl *EmployeeController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := ctl.delete.Do(c, id); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.Status(http.StatusNoContent)
}

func (ctl *EmployeeController) Search(c *gin.Context) {
	var (
		limit  = 20
		offset = 0
	)
	if v := c.Query("limit"); v != "" { if n, err := strconv.Atoi(v); err == nil { limit = n } }
	if v := c.Query("offset"); v != "" { if n, err := strconv.Atoi(v); err == nil { offset = n } }

	var companyID *string
	if v := c.Query("company_id"); v != "" { companyID = &v }
	var nameLike *string
	if v := c.Query("name_like"); v != "" { nameLike = &v }

	items, total, err := ctl.search.Do(c, usecase.EmployeeSearchIn{CompanyID: companyID, NameLike: nameLike, Limit: limit, Offset: offset})
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }

	arr := make([]gin.H, 0, len(items))
	for _, e := range items {
		arr = append(arr, httpx.ApplyMask(c, gin.H{
			"id": e.ID,
			"company_id": e.CompanyID,
			"name": e.Name,
			"email": e.Email,
			"phone": e.Phone,
		}))
	}
	c.JSON(http.StatusOK, gin.H{"items": arr, "total": total})
}