package main

type (
	Dictionary    map[string]string
	DictionaryErr string
)

const (
	ErrNotFound         = DictionaryErr("not found")
	ErrWordExists       = DictionaryErr("word already exists")
	ErrWordDoesNotExist = DictionaryErr("word does not exist")
)

func (d Dictionary) Search(key string) (string, error) {
	value, ok := d[key]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

func (d Dictionary) Add(key, value string) error {
	_, err := d.Search(key)

	switch err {
	case ErrNotFound:
		d[key] = value
	case nil:
		return ErrWordExists
	default:
		return err
	}
	return nil
}

func (d Dictionary) Update(key, newValue string) error {
	_, err := d.Search(key)
	if err != nil {
		return ErrWordDoesNotExist
	}
	d[key] = newValue
	return nil
}

func (d Dictionary) Delete(key string) {
	delete(d, key)
}

func (e DictionaryErr) Error() string {
	return string(e)
}
