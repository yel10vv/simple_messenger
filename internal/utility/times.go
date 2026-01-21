package utility

import "time"

type TimesProd struct {
}

func (tP *TimesProd) Get() int64 {
	return time.Now().Add(time.Hour).Unix()
}

// type timeMock struct {
// 	dist time.Duration
// }

// func (tM *timeMock) Get() int64 {
// 	return time.Now().Add(tM.dist).Unix()
// }

// type timeConstMock struct {
// 	ans int64
// }

// func (tCM *timeConstMock) Get() int64 {
// 	return tCM.ans
// }
