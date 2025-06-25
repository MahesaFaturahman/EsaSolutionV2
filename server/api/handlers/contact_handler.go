package handlers

import (
    "net/http"
    "encoding/json"
    "github.com/gorilla/mux"
    "your_project/server/api/models" // Adjust the import path as necessary
)

// ContactHandler handles contact-related API requests
type ContactHandler struct{}

// NewContactHandler creates a new ContactHandler
func NewContactHandler() *ContactHandler {
    return &ContactHandler{}
}

// GetContacts retrieves all contacts
func (h *ContactHandler) GetContacts(w http.ResponseWriter, r *http.Request) {
    contacts := []models.Contact{} // Fetch contacts from the database or service
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(contacts)
}

// CreateContact creates a new contact
func (h *ContactHandler) CreateContact(w http.ResponseWriter, r *http.Request) {
    var contact models.Contact
    if err := json.NewDecoder(r.Body).Decode(&contact); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    // Save contact to the database or service
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(contact)
}

// UpdateContact updates an existing contact
func (h *ContactHandler) UpdateContact(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]
    var contact models.Contact
    if err := json.NewDecoder(r.Body).Decode(&contact); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    // Update contact in the database or service using id
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(contact)
}

// DeleteContact deletes a contact
func (h *ContactHandler) DeleteContact(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]
    // Delete contact from the database or service using id
    w.WriteHeader(http.StatusNoContent)
}