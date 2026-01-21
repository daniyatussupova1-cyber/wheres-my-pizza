package httphandler

import (
	"fmt"
	"regexp"
	"unicode/utf8"
)

const (
	takeout  = "takeout"
	delivery = "delivery"
	dine_in  = "dine_in"
)

var order_type map[string]bool = map[string]bool{
	takeout:  true,
	delivery: true,
	dine_in:  true,
}

var customerNameRegex = regexp.MustCompile("^[A-Za-z]+([ '-][A-Za-z]+)*$")

func (h *Handler) validateCustomerName(name string) bool {
	return customerNameRegex.MatchString(name)
}

func (h *Handler) ValidateRequest(req RequestOrder) (bool, string) {
	if !h.validateCustomerName(req.CustomerName) {
		return false, "customer's name must not contain special characters other than spaces, hyphens, and apostrophes."
	}

	if utf8.RuneCountInString(req.CustomerName) < 1 || utf8.RuneCountInString(req.CustomerName) > 100 {
		return false, "customer's name must contain between 1 and 100 characters"
	}

	if !order_type[req.OrderType] {
		return false, "order type must be one of: 'dine_in', 'takeout', or 'delivery'"
	}

	if len(req.Items) < 1 || len(req.Items) > 20 {
		return false, "must contain between 1 and 20 items"
	}

	switch req.OrderType {
	case takeout:
		if req.DeliveryAddress != "" || req.TableNumber != 0 {
			return false, "must not be present delivery_address and table_number"
		}
	case delivery:
		if req.TableNumber != 0 {
			return false, "must not be present table_number"
		}
		if utf8.RuneCountInString(req.DeliveryAddress) < 10 {
			return false, "delivery address must contain min 10 characters"
		}
	case dine_in:
		if req.DeliveryAddress != "" {
			return false, "must not be present delivery_address"
		}
		if req.TableNumber < 1 || req.TableNumber > 100 {
			return false, "table_number must be between 1 and 100"
		}
	}

	for _, item := range req.Items {
		if utf8.RuneCountInString(item.Name) < 1 || utf8.RuneCountInString(item.Name) > 50 {
			return false, fmt.Sprintf("item name %s: must contain between 1-50 characters", item.Name)
		}
		if item.Quantity < 1 || item.Quantity > 10 {
			return false, fmt.Sprintf("item quantity %s: must be between 1 and 10", item.Name)
		}
		if item.Price < 0.01 || item.Price > 999.99 {
			return false, fmt.Sprintf("item price %s: must be between 0.01 and 999.99", item.Name)
		}
	}

	return true, ""
}
