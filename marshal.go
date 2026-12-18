// UUID (Universal Unique IDentifier)
// Copyright (C) 2026 Mikhail Dadaev
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package uuid

import (
	"encoding"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Public methods
func (uuid UUID) MarshalBinary() ([]byte, error) {
	buf := make([]byte, 16)
	copy(buf, uuid[:])
	return buf, nil
}
func (uuid UUID) MarshalJSON() ([]byte, error) {
	return marshalJSON(uuid), nil
}
func (uuid UUID) MarshalText() ([]byte, error) {
	buf := make([]byte, 36)
	encodeHex(buf, uuid)
	return buf, nil
}
func (uuid *UUID) UnmarshalBinary(data []byte) error {
	if len(data) != 16 {
		return ErrInvalidUUIDLength
	}
	copy(uuid[:], data)
	return nil
}
func (uuid *UUID) UnmarshalJSON(data []byte) error {
	if len(data) == 4 && string(data) == "null" {
		return ErrNullUUIDNotAllowed
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("uuid: %w", err)
	}
	return uuid.UnmarshalText([]byte(s))
}
func (uuid *UUID) UnmarshalText(data []byte) error {
	if len(data) == 0 {
		*uuid = UUID{}
		return nil
	}
	j := 0
	var raw [32]byte
	for _, b := range data {
		switch b {
		case '{', '}', '-':
			continue
		default:
			if j >= 32 {
				return ErrInvalidUUIDLength
			}
			raw[j] = b
			j++
		}
	}
	if j != 32 {
		return ErrInvalidUUIDLength
	}
	if _, err := hex.Decode(uuid[:], raw[:]); err != nil {
		return ErrInvalidUUIDString
	}
	return nil
}
func (nulluuid NullUUID) MarshalBinary() ([]byte, error) {
	if !nulluuid.Valid {
		return nil, nil
	}
	buf := make([]byte, 16)
	copy(buf, nulluuid.UUID[:])
	return buf, nil
}
func (nulluuid NullUUID) MarshalJSON() ([]byte, error) {
	if !nulluuid.Valid {
		return []byte("null"), nil
	}
	return marshalJSON(nulluuid.UUID), nil
}
func (nulluuid NullUUID) MarshalText() ([]byte, error) {
	if !nulluuid.Valid {
		return []byte("null"), nil
	}
	buf := make([]byte, 36)
	encodeHex(buf, nulluuid.UUID)
	return buf, nil
}
func (nulluuid *NullUUID) UnmarshalBinary(data []byte) error {
	if len(data) == 0 {
		nulluuid.UUID = UUID{}
		nulluuid.Valid = false
		return nil
	}
	if len(data) != 16 {
		return ErrInvalidUUIDLength
	}
	copy(nulluuid.UUID[:], data)
	nulluuid.Valid = true
	return nil
}
func (nulluuid *NullUUID) UnmarshalJSON(data []byte) error {
	if len(data) == 4 && string(data) == "null" {
		nulluuid.UUID = UUID{}
		nulluuid.Valid = false
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("uuid: %w", err)
	}
	if err := nulluuid.UUID.UnmarshalText([]byte(s)); err != nil {
		return err
	}
	nulluuid.Valid = true
	return nil
}
func (nulluuid *NullUUID) UnmarshalText(data []byte) error {
	if len(data) == 0 || (len(data) == 4 && string(data) == "null") {
		nulluuid.UUID = UUID{}
		nulluuid.Valid = false
		return nil
	}
	if err := nulluuid.UUID.UnmarshalText(data); err != nil {
		return err
	}
	nulluuid.Valid = true
	return nil
}

// Private variables
var (
	_ json.Marshaler             = NullUUID{}
	_ json.Marshaler             = UUID{}
	_ json.Unmarshaler           = &NullUUID{}
	_ json.Unmarshaler           = &UUID{}
	_ encoding.BinaryMarshaler   = NullUUID{}
	_ encoding.BinaryMarshaler   = UUID{}
	_ encoding.BinaryUnmarshaler = &NullUUID{}
	_ encoding.BinaryUnmarshaler = &UUID{}
	_ encoding.TextMarshaler     = NullUUID{}
	_ encoding.TextMarshaler     = UUID{}
	_ encoding.TextUnmarshaler   = &NullUUID{}
	_ encoding.TextUnmarshaler   = &UUID{}
)

// Private functions
func marshalJSON(uuid UUID) []byte {
	buf := make([]byte, 38)
	buf[0] = '"'
	encodeHex(buf[1:37], uuid)
	buf[37] = '"'
	return buf
}
