package request

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"reflect"
)

func Request[T any, U any](payload T) (U, error) {
	var result U

	//ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	//defer cancel()

	url := "http://localhost:3333/api/v3/image"

	p := &bytes.Buffer{}
	writer := multipart.NewWriter(p)
	val := reflect.ValueOf(payload)
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		value := val.Field(i).Interface()
		_ = writer.WriteField(field.Name, value.(string))
	}

	if err := writer.Close(); err != nil {
		slog.Error("Error to close writer: ", err.Error())
	}

	client := &http.Client{}
	req, err := http.NewRequest("POST", url, p)

	if err != nil {
		fmt.Println(err)
		return result, err
	}
	req.Header.Set("Authorization", "Basic aW1hZ2UtYXBpOmltYWdlc2VydmVy")

	req.Header.Set("Content-Type", writer.FormDataContentType())
	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return result, err
	}
	defer func() {
		err := res.Body.Close()
		if err != nil {
			slog.Error("Error to close body: ", err.Error())
		}
	}()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return result, err
	}

	if err := json.Unmarshal(body, &result); err != nil {
		slog.Error("cannot decode response: %v", err.Error())
		return result, err
	}

	return result, nil
}
