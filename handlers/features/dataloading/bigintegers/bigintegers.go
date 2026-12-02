package bigintegers

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// OrderID is beyond JavaScript's safe integer range, so the browser would round it.
const OrderID int64 = 900719925474099988

type Options struct {
	Preserve *bool `json:"preserve"`
}

type Order struct {
	ID int64 `json:"id"`
}

func (f *Order) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ID, rule.Required))
}

func Show(r *web.Request) *web.Response {
	options, err := r.Query[Options]()
	if err != nil {
		return web.Fail(err)
	}

	preserve := options.Preserve == nil || *options.Preserve
	inertia.PreserveBigIntegers(r, preserve)

	return inertia.Render("Features/DataLoading/BigIntegers", inertia.Props{
		"preserve":        preserve,
		"orderId":         OrderID,
		"expectedOrderId": strconv.FormatInt(OrderID, 10),
		"customerId":      42,
	})
}

func Store(r *web.Request) *web.Response {
	order, err := r.Validate[Order]()
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "receivedOrderId", strconv.FormatInt(order.ID, 10))

	return web.Back()
}
