package model

// All returns every GORM model registered for schema migration.
func All() []any {
	return []any{
		&DreamRecord{},
		&DreamTask{},
	}
}
