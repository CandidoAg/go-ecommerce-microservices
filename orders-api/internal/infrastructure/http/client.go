package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type HttpClient struct {
	usersURL        string
	inventoryURL    string
	notificationsURL string
}

func NewHttpClient(usersURL, inventoryURL, notificationsURL string) *HttpClient {
	return &HttpClient{
		usersURL:        usersURL,
		inventoryURL:    inventoryURL,
		notificationsURL: notificationsURL,
	}
}

// Ejemplo de cómo deberías tener tu función CheckUser en el cliente de orders-service:
func (c *HttpClient) CheckUser(userID int64) (bool, string, error) {
    url := fmt.Sprintf("%s/users/%d", c.usersURL, userID)
    
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return false, "", err
    }

    req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
    req.Header.Set("X-User-ID", strconv.FormatInt(userID, 10))
    req.Header.Set("X-User-Role", "admin")                    

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil || resp.StatusCode != http.StatusOK {
        return false, "", errors.New("usuario no disponible")
    }
    defer resp.Body.Close()

    var user struct {
        ID    int64  `json:"id"`
        Email string `json:"email"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return false, "", err
    }

    return true, user.Email, nil
}

// DeductStock descuenta stock llamando a inventory-api de forma segura
func (c *HttpClient) DeductStock(productID int64, quantity int) (float64, error) {
	client := &http.Client{}

	// 1. Obtener el producto usando http.NewRequest para añadir cabeceras
	getURL := fmt.Sprintf("%s/products/%d", c.inventoryURL, productID)
	reqGet, err := http.NewRequest("GET", getURL, nil)
	if err != nil {
		return 0, err
	}

	// Inyectar cabeceras internas de seguridad
	reqGet.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	reqGet.Header.Set("X-User-ID", "0")
	reqGet.Header.Set("X-User-Role", "admin")

	respGet, err := client.Do(reqGet)
	if err != nil {
		return 0, err
	}
	defer respGet.Body.Close()

	if respGet.StatusCode == http.StatusNotFound {
		return 0, errors.New("producto no encontrado en inventario")
	}

	var product struct {
		Price float64 `json:"price"`
	}
	if err := json.NewDecoder(respGet.Body).Decode(&product); err != nil {
		return 0, err
	}

	// 2. Hacer el POST para descontar stock usando http.NewRequest para añadir cabeceras
	bodyData, _ := json.Marshal(map[string]int{"quantity": quantity})
	postURL := fmt.Sprintf("%s/products/%d/deduct", c.inventoryURL, productID)
	
	reqPost, err := http.NewRequest("POST", postURL, bytes.NewBuffer(bodyData))
	if err != nil {
		return 0, err
	}

	reqPost.Header.Set("Content-Type", "application/json")
	reqPost.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	reqPost.Header.Set("X-User-ID", "0")
	reqPost.Header.Set("X-User-Role", "admin")

	respPost, err := client.Do(reqPost)
	if err != nil {
		return 0, err
	}
	defer respPost.Body.Close()

	if respPost.StatusCode != http.StatusOK {
		return 0, errors.New("stock insuficiente o error al descontar inventario")
	}

	return product.Price * float64(quantity), nil
}

// SendNotification dispara el aviso a notifications-api de forma segura
func (c *HttpClient) SendNotification(userID int64, email, message string) error {
	payload := map[string]interface{}{
		"user_id": userID,
		"email":   email,
		"message": message,
	}
	bodyData, _ := json.Marshal(payload)

	req, err := http.NewRequest(
		"POST", 
		fmt.Sprintf("%s/notifications", c.notificationsURL), 
		bytes.NewBuffer(bodyData),
	)
	if err != nil {
		return err
	}

	// Añadir todas las cabeceras de seguridad que exige el ZeroTrustAuthMiddleware
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req.Header.Set("X-User-ID", strconv.FormatInt(userID, 10))
	req.Header.Set("X-User-Role", "admin")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("error en notifications-api, status: %d", resp.StatusCode)
	}

	return nil
}