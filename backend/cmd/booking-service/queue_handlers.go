package main

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/internal/domain/patient"
	"backend/pkg/app_response/response"
	"backend/pkg/constants"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const boardContentType = "application/json; charset=utf-8"

func (h bookingHandlers) markComplete(c *gin.Context) {
	queueIDStr := c.Query("queueId")
	if queueIDStr == "" {
		queueIDStr = c.Param("id")
	}
	queueID, err := strconv.Atoi(queueIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid queue ID"})
		return
	}

	if err := h.bookingUsecase.UpdateBookingStatus(c.Request.Context(), queueID, constants.BookingStatusCompleted); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if h.redisClient.Client != nil {
		_ = h.redisClient.PublishQueueUpdate(c.Request.Context(), "completed")
	}

	c.JSON(http.StatusOK, response.NewCustomSuccessResponse(http.StatusOK, gin.H{"queue_id": queueID}, "Queue marked completed"))
}

func (h bookingHandlers) board(c *gin.Context) {
	ctx := c.Request.Context()
	if body, hit := h.cachedBoard(ctx); hit {
		c.Data(http.StatusOK, boardContentType, body)
		return
	}

	from, to := clinicDayBounds(time.Now())
	queues, err := h.bookingUsecase.GetBoardQueues(ctx, from, to, boardRowLimit)
	if err != nil {
		logrus.Errorf("Failed to load queue board: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load queue board"})
		return
	}

	nowServing, upNext, completed := groupBoardQueues(queues)
	body, err := json.Marshal(dtoqueue.BookingQueueBoardView{
		NowServing:   dtoqueue.ToBoardEntry(nowServing),
		UpNext:       dtoqueue.ToBoardEntries(upNext),
		Completed:    dtoqueue.ToBoardEntries(completed),
		TotalInQueue: len(queues),
		Timestamp:    time.Now().Format(time.RFC3339),
	})
	if err != nil {
		logrus.Errorf("Failed to encode queue board: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load queue board"})
		return
	}

	h.storeBoard(ctx, body)
	c.Data(http.StatusOK, boardContentType, body)
}

func groupBoardQueues(queues []*dtoqueue.BookingQueueResponse) (nowServing *dtoqueue.BookingQueueResponse, upNext, completed []*dtoqueue.BookingQueueResponse) {
	for _, q := range queues {
		switch {
		case q.BookingStatus == constants.BookingStatusInProgress:
			if nowServing == nil {
				nowServing = q
			} else {
				upNext = append(upNext, q)
			}
		case q.BookingStatus == constants.BookingStatusWaiting || q.BookingStatus == string(patient.BookingStatusWaiting):
			upNext = append(upNext, q)
		case q.BookingStatus == constants.BookingStatusCompleted || q.BookingStatus == string(patient.BookingStatusCompleted):
			if len(completed) < 5 {
				completed = append(completed, q)
			}
		}
	}
	return nowServing, upNext, completed
}
