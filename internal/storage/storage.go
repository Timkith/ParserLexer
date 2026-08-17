package storage

import (
	"awesomeProject2/internal/parser"
)

type SessionEntry = parser.SessionEntry

type Storage interface {
	Set(key string, value parser.SessionValue)
	Get(key string) (parser.SessionValue, error)
	Delete(key string) error
	Has(key string) bool
	SetMany(entries []parser.SessionEntry) error
	GetAll() ([]parser.SessionEntry, error)
	Clear() error
	Close() error
}
