package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/httpapi"
)

var createTaskMock = domain.Task{
	Title: "foo",
	Description: "bar",
}
var modifyTaskMock = domain.Task{
	Title: "foo2",
	Description: "bar2",
}

var createBody = fmt.Sprintf(`{"title": "%s", "description": "%s"}`,createTaskMock.Title,createTaskMock.Description)
var modifyBody = fmt.Sprintf(`{"title": "%s", "description": "%s"}`,modifyTaskMock.Title,modifyTaskMock.Description)
var emailSuffixCounter = 0

func setup(t *testing.T) (*httptest.Server, *http.Client, string) {
	t.Helper()
	t.Parallel()
	pool := newTestPool(t)
	server := httptest.NewServer(newHttpHandler(pool))
	t.Cleanup(server.Close)
	client := server.Client()
	token := registerAndLogin(t, server, client)
	return server, client, token
}

func setupAndCreateTask(t *testing.T) (*httptest.Server, *http.Client, string) {
	t.Helper()
	server, client, token := setup(t)
	resp := sendRequestWithToken(t, server, client, token, server.URL + "/tasks",http.MethodPost,strings.NewReader(createBody))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Want status code 201; received: %v",resp.Status)
	}
	return server, client, token
}

func registerAndLogin(t *testing.T, server *httptest.Server, client *http.Client) string {
	t.Helper()
	const testEmail = "foo@bar.baz"
	const testPass = "barbarbarbar"
	registerCredentials := domain.RegisterInput{
		Email: testEmail,
		Password: testPass,
	}
	jsonRegisterBody, err := json.Marshal(registerCredentials)
	if err != nil {t.Fatal(err)}
	resp, err := client.Post(server.URL + "/register", "application/json", bytes.NewReader(jsonRegisterBody))
	if err != nil {t.Fatal(err)}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Register status: %d; wanted 201;", resp.StatusCode)
	}
	resp, err = client.Post(server.URL + "/login", "application/json", bytes.NewReader(jsonRegisterBody))
	if err != nil {t.Fatal(err)}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Login status: %d; wanted 200;", resp.StatusCode)
	}
	var loginResponse domain.LoginOutput
	if err := json.NewDecoder(resp.Body).Decode(&loginResponse); err != nil {
		t.Fatal(err)
	}
	return loginResponse.Token
}

func sendRequestWithToken(t *testing.T, server *httptest.Server, client *http.Client, token string, url string, method string, body io.Reader) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, body)
	if err != nil {t.Fatal(err)}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil { t.Fatal(err) }
	return resp
}

func TestTasksApiPostValidInput(t *testing.T) {
	server, client, token := setup(t)
	body := fmt.Sprintf(`{"title": "%s", "description": "%s"}`,createTaskMock.Title,createTaskMock.Description)
	resp := sendRequestWithToken(t,server,client, token, server.URL + "/tasks",http.MethodPost,strings.NewReader(body))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Want status code 201; received: %v",resp.Status)
	}
	var created domain.Task
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("error decoding POST response: %v", err)
	}
	if created.Title != createTaskMock.Title || created.Description != createTaskMock.Description {
		t.Fatalf("mismatching task values between request and response body. Returned: %v", created)
	}
}

func TestTasksApiPostInValidInputWrongKey(t *testing.T) {
	server, client,token := setup(t)
	body := fmt.Sprintf(`{"title": "%s", "desc": "%s"}`,createTaskMock.Title,createTaskMock.Description)
	resp := sendRequestWithToken(t,server,client,token,server.URL + "/tasks",http.MethodPost,strings.NewReader(body))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Want status code 400; received: %v",resp.Status)
	}
}

func TestTasksApiPostInValidEmptyTitle(t *testing.T) {
	server, client,token := setup(t)
	body := fmt.Sprintf(`{"title": "", "description": "%s"}`,createTaskMock.Description)
	resp := sendRequestWithToken(t,server,client,token,server.URL + "/tasks",http.MethodPost,strings.NewReader(body))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Want status code 400; received: %v",resp.Status)
	}
}


func TestTasksApiPostBrokenJSON(t *testing.T) {
	server, client,token := setup(t)
	body := fmt.Sprintf(`{"title": "%s", "des}`,createTaskMock.Title)
	resp := sendRequestWithToken(t,server,client,token,server.URL + "/tasks",http.MethodPost,strings.NewReader(body))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Want status code 400; received: %v",resp.Status)
	}
}

func TestTasksApiGetById(t *testing.T) {
	server, client, token := setupAndCreateTask(t)
	resp := sendRequestWithToken(t,server,client,token,server.URL + "/tasks/1",http.MethodGet,nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Want status code 200; received: %v",resp.Status)
	}
	var getByIdResponseTask domain.Task
	if err := json.NewDecoder(resp.Body).Decode(&getByIdResponseTask); err != nil {
		t.Fatalf("error decoding GET response: %v", err)
	}
	if getByIdResponseTask.Title != createTaskMock.Title || getByIdResponseTask.Description != createTaskMock.Description {
		t.Fatalf("mismatching task values between request and response body. Returned: %v", getByIdResponseTask)
	}
}

func TestTasksApiList(t *testing.T) {
	server, client, token := setupAndCreateTask(t)
	resp := sendRequestWithToken(t,server,client, token, server.URL + "/tasks",http.MethodGet,nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Want status code 200; received: %v",resp.Status)
	}
	var listTasksResponse httpapi.ListResponseBody
	if err := json.NewDecoder(resp.Body).Decode(&listTasksResponse); err != nil {
		t.Fatalf("error decoding GET response: %v", err)
	}
	taskList := listTasksResponse.Data
	if len(taskList) != 1 {
		t.Fatalf("list tasks is returning: %d. Expected one task", len(taskList))
	}
	if taskList[0].Title != createTaskMock.Title || taskList[0].Description != createTaskMock.Description {
		t.Fatalf("mismatching task values between request and response body. Returned: %v", taskList)
	}
}

func TestTasksApiUpdateSuccess(t *testing.T) {
	server, client, token := setupAndCreateTask(t)
	resp := sendRequestWithToken(t, server, client, token, server.URL + "/tasks/1", http.MethodPut, strings.NewReader(modifyBody))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Want status code 200; received: %v",resp.Status)
	}
	defer resp.Body.Close()
	// Verify updated resource
	resp = sendRequestWithToken(t, server, client, token, server.URL + "/tasks/1", http.MethodGet, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Want status code 200; received: %v",resp.Status)
	}
	defer resp.Body.Close()
	var getByIdResponseTask domain.Task
	if err := json.NewDecoder(resp.Body).Decode(&getByIdResponseTask); err != nil {
		t.Fatalf("error decoding GET response: %v", err)
	}
	if getByIdResponseTask.Title != modifyTaskMock.Title || getByIdResponseTask.Description != modifyTaskMock.Description {
		t.Fatalf("mismatching task values between request and response body. Returned: %v", getByIdResponseTask)
	}
}

func TestTasksApiUpdateInvalidId(t *testing.T) {
	server, client, token := setupAndCreateTask(t)
	// Update resource
	resp := sendRequestWithToken(t, server, client, token, server.URL + "/tasks/99", http.MethodPut, strings.NewReader(modifyBody))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Want status code 404; received: %v",resp.Status)
	}
	defer resp.Body.Close()
}

func TestTasksApiDelete(t *testing.T) {
	server, client, token := setupAndCreateTask(t)
	resp := sendRequestWithToken(t, server, client, token, server.URL + "/tasks/1", http.MethodDelete, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("Want status code 204; received: %v",resp.Status)
	}
	// check if it was not found
	resp = sendRequestWithToken(t, server, client, token, server.URL + "/tasks/1", http.MethodGet, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Want status code 404; received: %v",resp.Status)
	}
}
