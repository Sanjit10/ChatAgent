package main

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type OTP struct {
	Key     string
	Created time.Time
}

type RetentionMap map[string]OTP

func NewRetentionMap(ctx context.Context, retentionDuration time.Duration) RetentionMap {
	rm := make(RetentionMap)
	go rm.Retention(ctx, retentionDuration)
	return rm
}

func (rm RetentionMap) NewOTP() OTP {
	o := OTP{
		Key:     uuid.NewString(),
		Created: time.Now(),
	}
	rm[o.Key] = o
	return o
}

func (rm RetentionMap) VerifyOTP(otp string) bool {
	if _, ok := rm[otp]; !ok {
		return false
	}
	delete(rm, otp)
	return true
}

func (rm RetentionMap) Retention(ctx context.Context, retentionDuration time.Duration) {
	clenupTicker := time.NewTicker(500 * time.Millisecond)
	for {
		select {
		case <-clenupTicker.C:
			for _, otp := range rm {
				if otp.Created.Add(retentionDuration).Before(time.Now()) {
					delete(rm, otp.Key)
				}
			}
		case <-ctx.Done():
			return
		}
	}
}
