package main

import (
	dtoqueue "backend/internal/domain/dto/queue"
	serviceusecase "backend/internal/usecase/service_usecase"
	"backend/pkg/common/pagination"
	"backend/pkg/constants"
	"context"
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	goredis "github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type queueView func([]*dtoqueue.BookingQueueResponse) any

func staffQueueView(queues []*dtoqueue.BookingQueueResponse) any {
	return queues
}

func publicQueueView(queues []*dtoqueue.BookingQueueResponse) any {
	return dtoqueue.ToBoardEntries(queues)
}

func queueSocketHandler(upgrader *websocket.Upgrader, hub *Hub, bookingUsecase serviceusecase.BookingQueueUseCase, view queueView) gin.HandlerFunc {
	return func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			logrus.Errorf("WebSocket upgrade failed: %v", err)
			return
		}

		client := newWSClient(conn)
		go client.writePump()
		hub.register <- client
		defer func() {
			hub.unregister <- client
		}()

		pag := &pagination.Pagination{Page: 1, PageSize: 50}
		if queues, err := bookingUsecase.GetBookingQueues(c.Request.Context(), pag); err == nil {
			if !sendQueueMessage(client, "queue_list", view(queues)) {
				return
			}
		}

		for {
			_, msgBytes, err := conn.ReadMessage()
			if err != nil {
				break
			}

			var req map[string]interface{}
			if err := json.Unmarshal(msgBytes, &req); err == nil && req["type"] == "get_queues" {
				queues, _ := bookingUsecase.GetBookingQueues(c.Request.Context(), pag)
				if !sendQueueMessage(client, "queue_list", view(queues)) {
					return
				}
			}
		}
	}
}

func marshalQueueMessage(messageType string, data any) ([]byte, error) {
	return json.Marshal(gin.H{"type": messageType, "data": data})
}

func sendQueueMessage(client *wsClient, messageType string, data any) bool {
	payload, err := marshalQueueMessage(messageType, data)
	if err != nil {
		logrus.Errorf("Failed to marshal %s message: %v", messageType, err)
		return true
	}
	return client.enqueue(payload)
}

func subscribeQueueUpdates(ctx context.Context, redisClient *goredis.Client, bookingUsecase serviceusecase.BookingQueueUseCase, staffHub, publicHub *Hub) {
	pubsub := redisClient.Subscribe(ctx, constants.CHANNEL_REDIS)
	for msg := range pubsub.Channel() {
		logrus.Infof("Redis event received on %s: %s", constants.CHANNEL_REDIS, msg.Payload)

		queues, err := bookingUsecase.GetBookingQueues(context.Background(), &pagination.Pagination{Page: 1, PageSize: 50})
		if err != nil {
			continue
		}
		broadcastQueueUpdate(staffHub, queues, staffQueueView)
		broadcastQueueUpdate(publicHub, queues, publicQueueView)
	}
}

func broadcastQueueUpdate(hub *Hub, queues []*dtoqueue.BookingQueueResponse, view queueView) {
	payload, err := marshalQueueMessage("queue_updated", view(queues))
	if err != nil {
		return
	}
	hub.broadcast <- payload
}
