package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"food-delivery-backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type fakeNotifier struct {
	calls int
}

func (f *fakeNotifier) SendOrderCreated(order models.Order) error {
	f.calls++
	return nil
}

func (f *fakeNotifier) CheckHealth() error {
	return nil
}

func init() {
	gin.SetMode(gin.TestMode)
}

func newDryRunDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(postgres.Open("host=localhost user=postgres password=postgres dbname=food_delivery port=5432 sslmode=disable"), &gorm.Config{
		DryRun: true,
	})
	if err != nil {
		t.Fatalf("open dry-run db: %v", err)
	}

	return db
}

func performRequest(method, path, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	return performRequestWithRoute(method, path, path, body, handler)
}

func performRequestWithRoute(method, routePath, requestPath, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	router := gin.New()
	router.Handle(method, routePath, handler)

	req := httptest.NewRequest(method, requestPath, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestRegisterRejectsInvalidPayload(t *testing.T) {
	h := NewAuthHandler(nil)

	w := performRequest(http.MethodPost, "/register", `{"username":"demo","password":"123"}`, h.Register)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestLoginRejectsInvalidPayload(t *testing.T) {
	h := NewAuthHandler(nil)

	w := performRequest(http.MethodPost, "/login", `{"username":""}`, h.Login)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateRestaurantRejectsMissingAddress(t *testing.T) {
	h := NewRestaurantHandler(nil)

	w := performRequest(http.MethodPost, "/restaurants", `{"name":"Central Pizza"}`, h.CreateRestaurant)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateRestaurantReturnsCreated(t *testing.T) {
	h := NewRestaurantHandler(newDryRunDB(t))

	w := performRequest(http.MethodPost, "/restaurants", `{"name":"Central Pizza","address":"Main street","phone":"777"}`, h.CreateRestaurant)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetRestaurantsReturnsOK(t *testing.T) {
	h := NewRestaurantHandler(newDryRunDB(t))

	w := performRequest(http.MethodGet, "/restaurants", "", h.GetRestaurants)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateMenuItemRejectsMissingRestaurant(t *testing.T) {
	h := NewMenuItemHandler(nil)

	w := performRequest(http.MethodPost, "/menu-items", `{"name":"Burger","price":1200}`, h.CreateMenuItem)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateMenuItemReturnsCreated(t *testing.T) {
	h := NewMenuItemHandler(newDryRunDB(t))

	w := performRequest(http.MethodPost, "/menu-items", `{"name":"Burger","price":1200,"restaurant_id":1}`, h.CreateMenuItem)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateOrderRejectsEmptyItems(t *testing.T) {
	h := NewOrderHandlerWithNotifier(nil, nil)

	w := performRequest(http.MethodPost, "/orders", `{"user_name":"demo","items":[]}`, h.CreateOrder)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateOrderReturnsCreatedAndNotifies(t *testing.T) {
	notifier := &fakeNotifier{}
	h := NewOrderHandlerWithNotifier(newDryRunDB(t), notifier)

	w := performRequest(http.MethodPost, "/orders", `{"user_name":"demo","items":[{"menu_item_id":1,"quantity":2}]}`, h.CreateOrder)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if notifier.calls != 1 {
		t.Fatalf("expected notifier to be called once, got %d", notifier.calls)
	}
}

func TestUpdateOrderStatusRejectsInvalidStatus(t *testing.T) {
	h := NewOrderHandlerWithNotifier(nil, nil)

	w := performRequestWithRoute(http.MethodPut, "/orders/:id/status", "/orders/1/status", `{"status":"unknown"}`, h.UpdateOrderStatus)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpdateOrderStatusReturnsOKAndNotifies(t *testing.T) {
	notifier := &fakeNotifier{}
	h := NewOrderHandlerWithNotifier(newDryRunDB(t), notifier)

	w := performRequestWithRoute(http.MethodPut, "/orders/:id/status", "/orders/1/status", `{"status":"completed"}`, h.UpdateOrderStatus)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if notifier.calls != 1 {
		t.Fatalf("expected notifier to be called once, got %d", notifier.calls)
	}
}
