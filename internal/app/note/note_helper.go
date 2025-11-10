package note

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetIdByParams(c *gin.Context) (int, error) {

	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)

	if err != nil {
		return 0, fmt.Errorf("ID '%s' bukan format angka yang valid", idStr)
	}

	return id, nil
}
