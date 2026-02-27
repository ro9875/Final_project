package customtypes

import (
    "database/sql"
    "encoding/json"
)

type NullFloat64 struct {
    sql.NullFloat64
}

func (nf *NullFloat64) UnmarshalJSON(data []byte) error {
    if string(data) == "null" {
        nf.Valid = false
        return nil
    }
    var f float64
    if err := json.Unmarshal(data, &f); err != nil {
        return err
    }
    nf.Float64 = f
    nf.Valid = true
    return nil
}