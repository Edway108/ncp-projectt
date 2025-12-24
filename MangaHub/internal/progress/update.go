package progress

import (
	"MangaHub/internal/tcp"
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type UpdateProgressRequest struct {
	Chapter int `json:"chapter"`
}

func UpdateProgress(db *sql.DB, hub *tcp.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		mangaID := c.Param("manga_id")

		var req UpdateProgressRequest
		if err := c.ShouldBindJSON(&req); err != nil || req.Chapter < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chapter"})
			return
		}

		res, err := db.Exec(
			`UPDATE user_progress
			 SET current_chapter = ?, updated_at = ?
			 WHERE user_id = ? AND manga_id = ?`,
			req.Chapter, time.Now(), userID, mangaID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
			return
		}

		rows, _ := res.RowsAffected()
		if rows == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Manga not in library"})
			return
		}

		hub.Broadcast(userID, tcp.Message{
			Type:    "progress_update",
			MangaID: mangaID,
			Chapter: req.Chapter,
		})
		log.Println("Broadcast progress update", mangaID, req.Chapter)

		c.JSON(http.StatusOK, gin.H{
			"message": "Progress updated",
		})
	}
}
