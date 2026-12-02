package dtoqueue

import "strings"

type BookingQueueBoardEntry struct {
	QueueNumber   string `json:"queue_number"`
	PatientName   string `json:"patient_name"`
	BookingStatus string `json:"booking_status"`
	RoomNumber    string `json:"room_number"`
}

type BookingQueueBoardView struct {
	NowServing   *BookingQueueBoardEntry   `json:"now_serving"`
	UpNext       []*BookingQueueBoardEntry `json:"up_next"`
	Completed    []*BookingQueueBoardEntry `json:"completed"`
	TotalInQueue int                       `json:"total_in_queue"`
	Timestamp    string                    `json:"timestamp"`
}

func ToBoardEntry(bq *BookingQueueResponse) *BookingQueueBoardEntry {
	if bq == nil {
		return nil
	}
	return &BookingQueueBoardEntry{
		QueueNumber:   bq.QueueNumber,
		PatientName:   maskName(bq.PatientName),
		BookingStatus: bq.BookingStatus,
		RoomNumber:    bq.RoomNumber,
	}
}

func ToBoardEntries(queues []*BookingQueueResponse) []*BookingQueueBoardEntry {
	entries := make([]*BookingQueueBoardEntry, len(queues))
	for i, q := range queues {
		entries[i] = ToBoardEntry(q)
	}
	return entries
}

func maskName(name string) string {
	words := strings.Fields(name)
	for i, word := range words {
		runes := []rune(word)
		words[i] = string(runes[0]) + strings.Repeat("*", len(runes)-1)
	}
	return strings.Join(words, " ")
}
