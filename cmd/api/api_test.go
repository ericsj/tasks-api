package main

import (
	"encoding/json"
	"fmt"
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

func setup(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	t.Parallel()
	pool := newTestPool(t)
	server := httptest.NewServer(newHttpHandler(pool))
	t.Cleanup(server.Close)
	client := server.Client()
	return server, client
}

func setupAndCreateTask(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	server, client := setup(t)
	resp, err := client.Post(server.URL + "/tasks", "application/json",strings.NewReader(createBody))
	if err != nil { t.Fatal(err)}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Want status code 201; received: %v",resp.Status)
	}
	return server, client
}

func TestTasksApiPostValidInput(t *testing.T) {
	server, client := setup(t)
	body := fmt.Sprintf(`{"title": "%s", "description": "%s"}`,createTaskMock.Title,createTaskMock.Description)
	resp, err := client.Post(server.URL + "/tasks", "application/json",strings.NewReader(body))
	if err != nil { t.Fatal(err)}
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
	server, client := setup(t)
	body := fmt.Sprintf(`{"title": "%s", "desc": "%s"}`,createTaskMock.Title,createTaskMock.Description)
	resp, err := client.Post(server.URL + "/tasks", "application/json",strings.NewReader(body))
	if err != nil { t.Fatal(err)}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Want status code 400; received: %v",resp.Status)
	}
}

func TestTasksApiPostInValidEmptyTitle(t *testing.T) {
	server, client := setup(t)
	body := fmt.Sprintf(`{"title": "", "description": "%s"}`,createTaskMock.Description)
	resp, err := client.Post(server.URL + "/tasks", "application/json",strings.NewReader(body))
	if err != nil { t.Fatal(err)}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Want status code 400; received: %v",resp.Status)
	}
}


func TestTasksApiPostBrokenJSON(t *testing.T) {
	server, client := setup(t)
	body := fmt.Sprintf(`{"title": "%s", "des}`,createTaskMock.Title)
	resp, err := client.Post(server.URL + "/tasks", "application/json",strings.NewReader(body))
	if err != nil { t.Fatal(err)}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Want status code 400; received: %v",resp.Status)
	}
}

func TestTasksApiGetById(t *testing.T) {
	server, client := setupAndCreateTask(t)
	resp, err := client.Get(server.URL + "/tasks/1")
	if err != nil { t.Fatal(err)}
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
	server, client := setupAndCreateTask(t)
	resp, err := client.Get(server.URL + "/tasks")
	if err != nil { t.Fatal(err)}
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
	server, client := setupAndCreateTask(t)
	// Update resource
	req, err := http.NewRequest(http.MethodPut, server.URL+"/tasks/1", strings.NewReader(modifyBody))
	if err != nil { t.Fatal(err)}
	resp,err := client.Do(req)
	if err != nil { t.Fatal(err)}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Want status code 200; received: %v",resp.Status)
	}
	defer resp.Body.Close()
	// Verify updated resource
	resp, err = client.Get(server.URL + "/tasks/1")
	if err != nil { t.Fatal(err)}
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
	server, client := setupAndCreateTask(t)
	// Update resource
	req, err := http.NewRequest(http.MethodPut, server.URL+"/tasks/99", strings.NewReader(modifyBody))
	if err != nil { t.Fatal(err)}
	resp,err := client.Do(req)
	if err != nil { t.Fatal(err)}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Want status code 404; received: %v",resp.Status)
	}
	defer resp.Body.Close()
}

func TestTasksApiDelete(t *testing.T) {
	server, client := setupAndCreateTask(t)
	// delete resource
	req, err := http.NewRequest(http.MethodDelete, server.URL + "/tasks/1",nil)
	if err != nil { t.Fatal(err)}
	resp,err := client.Do(req)
	if err != nil { t.Fatal(err)}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("Want status code 204; received: %v",resp.Status)
	}
	// check if it was not found
	resp, err = client.Get(server.URL + "/tasks/1")
	if err != nil { t.Fatal(err)}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Want status code 404; received: %v",resp.Status)
	}
}
