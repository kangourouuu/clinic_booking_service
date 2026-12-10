package main

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/pkg/constants"
	"testing"

	"github.com/stretchr/testify/assert"
)

func queueWithStatus(id int, status string) *dtoqueue.BookingQueueResponse {
	return &dtoqueue.BookingQueueResponse{QueueId: id, BookingStatus: status}
}

func TestGroupBoardQueuesSplitsByStatus(t *testing.T) {
	queues := []*dtoqueue.BookingQueueResponse{
		queueWithStatus(1, constants.BookingStatusInProgress),
		queueWithStatus(2, constants.BookingStatusWaiting),
		queueWithStatus(3, constants.BookingStatusInProgress),
		queueWithStatus(4, constants.BookingStatusPendingPayment),
	}

	nowServing, upNext, completed := groupBoardQueues(queues)
	assert.Equal(t, 1, nowServing.QueueId)
	assert.Equal(t, []int{2, 3}, []int{upNext[0].QueueId, upNext[1].QueueId})
	assert.Empty(t, completed)
}

func TestGroupBoardQueuesCapsCompletedAtFive(t *testing.T) {
	var queues []*dtoqueue.BookingQueueResponse
	for i := 1; i <= 6; i++ {
		queues = append(queues, queueWithStatus(i, constants.BookingStatusCompleted))
	}

	nowServing, upNext, completed := groupBoardQueues(queues)
	assert.Nil(t, nowServing)
	assert.Empty(t, upNext)
	assert.Len(t, completed, 5)
}

func TestGroupBoardQueuesEmptyInput(t *testing.T) {
	nowServing, upNext, completed := groupBoardQueues(nil)
	assert.Nil(t, nowServing)
	assert.Empty(t, upNext)
	assert.Empty(t, completed)
}
