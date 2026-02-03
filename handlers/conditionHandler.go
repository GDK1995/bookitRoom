package handlers

import (
	"bookitRoom/entities"
	"bookitRoom/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ConditionHandler interface {
	AddConditionPost(w http.ResponseWriter, r *http.Request)
	DeleteConditionDelete(w http.ResponseWriter, r *http.Request)
	UpdateConditionPatch(w http.ResponseWriter, r *http.Request)
	GetConditionGet(w http.ResponseWriter, r *http.Request)
}

type conditionHandler struct {
	conditionService services.ConditionService
}

func NewConditionHandler(conditionService services.ConditionService) ConditionHandler {
	return &conditionHandler{conditionService: conditionService}
}

func (conditionHandler *conditionHandler) AddConditionPost(w http.ResponseWriter, r *http.Request) {
	var condition entities.Condition
	err := json.NewDecoder(r.Body).Decode(&condition)
	if err != nil {
		return
	}

	errTwo := conditionHandler.conditionService.AddConditionS(condition)
	if errTwo != nil {
		return
	}
}

func (conditionHandler *conditionHandler) DeleteConditionDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strId := vars["cond_id"]

	id, err := strconv.Atoi(strId)
	if err != nil {
		return
	}

	errTwo := conditionHandler.conditionService.DeleteConditionS(id)
	if errTwo != nil {
		return
	}
}

func (conditionHandler *conditionHandler) UpdateConditionPatch(w http.ResponseWriter, r *http.Request) {
	var updCond entities.Condition
	err := json.NewDecoder(r.Body).Decode(&updCond)
	if err != nil {
		return
	}

	errTwo := conditionHandler.conditionService.UpdateConditionS(updCond)
	if errTwo != nil {
		return
	}
}

func (conditionHandler *conditionHandler) GetConditionGet(w http.ResponseWriter, r *http.Request) {
	conditions, err := conditionHandler.conditionService.GetAllConditionS()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&conditions)
	if errTwo != nil {
		return
	}
}
