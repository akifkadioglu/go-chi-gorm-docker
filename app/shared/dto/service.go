package shared_dto

type Service[T any] struct {
	Data    T      `json:"data"`
	Service string `json:"service"`
}
