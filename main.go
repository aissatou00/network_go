package main

import (
	"encoding/json"
	// "fmt"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"log"
)


type Response struct {
    Type     string    `json:"type"`
    Features []Feature `json:"features"`
}

type Feature struct {
    Type     string   `json:"type"`
    Geometry Geometry `json:"geometry"`
	Coordinates Coordinates `json:"coordinates"`
}

type Geometry struct {
    Type        string    `json:"type"`
    Coordinates []float64 `json:"coordinates"`
}

type Coordinates struct {
	longitude float64
	latitude float64
}

func main() {
router := gin.Default()


router.GET("/coverage", func(c *gin.Context) {
	response, err := http.Get("https://data.geopf.fr/geocodage/search?q=paris&LIMIT=1")
	

    data, _ := io.ReadAll(response.Body)

    var result Response
    err = json.Unmarshal(data, &result)
	 if err != nil {
        log.Fatal(err)
    }

	lon := result.Features[0]
	lat := result.Features[0]

	fmt.Println("Latitude :", lat)
	fmt.Println("Longitude:", lon)
	// // c.IndentedJSON(http.StatusNotFound, gin.H{"message": "api not found"})
	
	// })
	
})
router.Run(":8080")


}






