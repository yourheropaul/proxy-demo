package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
	"github.com/yourheropaul/proxy-demo/stdlib/auth"
)

type mockInput struct {
	A int
}

type mockOutput struct {
	B int
}

var errOccurred = errors.New("an error occurred")

func mockErrorThrowingResolverFunction(_ context.Context, i mockInput) (mockOutput, error) {
	return mockOutput{}, errOccurred
}

func mockDuplicatingResolverFunc(_ context.Context, i mockInput) (mockOutput, error) {
	return mockOutput{
		B: i.A,
	}, nil
}

func Test_ItCanHandleConnections(t *testing.T) {
	handler := NewHandler()
	ts := httptest.NewServer(handler)
	defer ts.Close()

	addr := strings.Replace(ts.URL, "http", "ws", 1)
	c, _, err := websocket.DefaultDialer.Dial(addr, nil)
	require.NoError(t, err)
	// nolint
	defer c.Close()
}

func Test_ItReturnsAnErrorWhenItReceivesAnUnexpectedMessage(t *testing.T) {
	handler := NewHandler()
	ts := httptest.NewServer(handler)
	defer ts.Close()

	addr := strings.Replace(ts.URL, "http", "ws", 1)
	c, _, err := websocket.DefaultDialer.Dial(addr, nil)
	require.NoError(t, err)
	// nolint
	defer c.Close()

	msgChan := make(chan []byte, 1)
	errChan := make(chan error, 1)

	go func() {
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				errChan <- err
			}
			msgChan <- message
		}
	}()

	message := RawJSONMessage{
		Op:   "unknown",
		Args: []byte("{}"),
	}
	jsn, err := json.Marshal(message)
	require.NoError(t, err)
	require.NoError(t, c.WriteMessage(websocket.TextMessage, jsn))

	select {
	case err := <-errChan:
		t.Fatal(err.Error())

	case msg := <-msgChan:
		expected, err := json.Marshal(JSONError{Args: Errors{Error: "unknown operation 'unknown'"}})
		require.NoError(t, err)
		require.Equal(t, string(expected), strings.Trim(string(msg), "\n"))
	}
}

func Test_ItCanhandleNominatedMessageTypes(t *testing.T) {
	handler := NewHandler()
	Handle(handler, "test", mockDuplicatingResolverFunc)

	ts := httptest.NewServer(handler)
	defer ts.Close()

	addr := strings.Replace(ts.URL, "http", "ws", 1)
	c, _, err := websocket.DefaultDialer.Dial(addr, nil)
	require.NoError(t, err)
	// nolint
	defer c.Close()

	msgChan := make(chan []byte, 1)
	errChan := make(chan error, 1)

	go func() {
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				errChan <- err
			}
			msgChan <- message
		}
	}()

	input := mockInput{A: 1}
	inputJson, err := json.Marshal(input)
	require.NoError(t, err)

	output := JSONMessage[mockOutput]{Op: "test", Args: mockOutput{B: 1}}
	outputJson, err := json.Marshal(output)
	require.NoError(t, err)

	message := RawJSONMessage{
		Op:   "test",
		Args: inputJson,
	}
	jsn, err := json.Marshal(message)
	require.NoError(t, err)
	require.NoError(t, c.WriteMessage(websocket.TextMessage, jsn))

	select {
	case err := <-errChan:
		t.Fatal(err.Error())

	case msg := <-msgChan:
		require.Equal(t, string(outputJson), strings.Trim(string(msg), "\n"))
	}
}

func Test_ItCanHandleErrorsFromResolverFunctions(t *testing.T) {
	handler := NewHandler()
	Handle(handler, "test", mockErrorThrowingResolverFunction)

	ts := httptest.NewServer(handler)
	defer ts.Close()

	addr := strings.Replace(ts.URL, "http", "ws", 1)
	c, _, err := websocket.DefaultDialer.Dial(addr, nil)
	require.NoError(t, err)
	// nolint
	defer c.Close()

	msgChan := make(chan []byte, 1)
	errChan := make(chan error, 1)

	go func() {
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				errChan <- err
			}
			msgChan <- message
		}
	}()

	input := mockInput{A: 1}
	inputJson, err := json.Marshal(input)
	require.NoError(t, err)

	message := RawJSONMessage{
		Op:   "test",
		Args: inputJson,
	}
	jsn, err := json.Marshal(message)
	require.NoError(t, err)
	require.NoError(t, c.WriteMessage(websocket.TextMessage, jsn))

	select {
	case err := <-errChan:
		t.Fatal(err.Error())

	case msg := <-msgChan:
		expected, err := json.Marshal(JSONError{Op: "test", Args: Errors{Error: errOccurred.Error()}})
		require.NoError(t, err)
		require.Equal(t, string(expected), strings.Trim(string(msg), "\n"))
	}
}

func Test_ItCanSetAndUseAnAuthToken(t *testing.T) {
	tokenChan := make(chan string, 1)
	errChan := make(chan error, 1)

	handler := NewHandler()
	Handle(handler, "test", func(ctx context.Context, _ mockInput) (mockOutput, error) {
		token, exists := auth.TokenFromContext(ctx)
		if !exists {
			errChan <- errors.New("no token available in resolver")
		}
		tokenChan <- token
		return mockOutput{}, nil
	})

	ts := httptest.NewServer(handler)
	defer ts.Close()

	addr := strings.Replace(ts.URL, "http", "ws", 1)
	c, _, err := websocket.DefaultDialer.Dial(addr, nil)
	require.NoError(t, err)
	// nolint
	defer c.Close()

	tokenId := gofakeit.UUID()
	require.NoError(t, err)

	input := SetAuthTokenArgs{Token: tokenId}
	inputJson, err := json.Marshal(input)
	require.NoError(t, err)

	message := RawJSONMessage{
		Op:   OpSetAuthToken,
		Args: inputJson,
	}
	jsn, err := json.Marshal(message)
	require.NoError(t, err)
	require.NoError(t, c.WriteMessage(websocket.TextMessage, jsn))

	input2 := mockInput{A: 1}
	inputJson, err = json.Marshal(input2)
	require.NoError(t, err)
	message = RawJSONMessage{
		Op:   "test",
		Args: inputJson,
	}
	jsn, err = json.Marshal(message)
	require.NoError(t, err)
	require.NoError(t, c.WriteMessage(websocket.TextMessage, jsn))

	select {
	case err := <-errChan:
		t.Fatal(err.Error())

	case token := <-tokenChan:
		require.Equal(t, tokenId, token)
	}
}
