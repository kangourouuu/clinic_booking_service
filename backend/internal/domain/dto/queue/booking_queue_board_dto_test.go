package dtoqueue

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToBoardEntryMasksNameAndDropsPersonalData(t *testing.T) {
	bq := &BookingQueueResponse{
		QueueId:            7,
		QueueNumber:        "A-101",
		PatientName:        "Nguyen Van An",
		PatientEmail:       "an@example.com",
		PatientPhoneNumber: "0901234567",
		PaymentIntentId:    "pi_secret",
		Notes:              "allergic to penicillin",
		BookingStatus:      "waiting",
		RoomNumber:         "Room 101",
	}

	entry := ToBoardEntry(bq)
	assert.Equal(t, "A-101", entry.QueueNumber)
	assert.Equal(t, "N***** V** A*", entry.PatientName)
	assert.Equal(t, "waiting", entry.BookingStatus)
	assert.Equal(t, "Room 101", entry.RoomNumber)

	raw, err := json.Marshal(entry)
	assert.NoError(t, err)
	var fields map[string]any
	assert.NoError(t, json.Unmarshal(raw, &fields))
	for _, forbidden := range []string{"patient_email", "patient_phone_number", "payment_intent_id", "notes", "patient_id", "doctor_name"} {
		assert.NotContains(t, fields, forbidden)
	}
}

func TestMaskNameBoundaries(t *testing.T) {
	assert.Equal(t, "", ToBoardEntry(&BookingQueueResponse{PatientName: ""}).PatientName)
	assert.Equal(t, "A", ToBoardEntry(&BookingQueueResponse{PatientName: "A"}).PatientName)
	assert.Equal(t, "Đ***", ToBoardEntry(&BookingQueueResponse{PatientName: "Đặng"}).PatientName)
	assert.Equal(t, "N*****", ToBoardEntry(&BookingQueueResponse{PatientName: "  Nguyen  "}).PatientName)
}

func TestToBoardEntryNilReturnsNil(t *testing.T) {
	assert.Nil(t, ToBoardEntry(nil))
}

func TestToBoardEntriesEmptyInputGivesEmptySlice(t *testing.T) {
	assert.Empty(t, ToBoardEntries(nil))
	assert.NotNil(t, ToBoardEntries(nil))
}
