package main

// listCouriersDoc godoc
// @Summary      List couriers (Spec-First Contract)
// @Description  Returns a paginated list of couriers filtered by availability status and delivery area.
// @Tags         couriers
// @Produce      json
// @Param        status  query     string  false  "Courier status (offline, available, busy)"
// @Param        area    query     string  false  "Delivery zone"
// @Param        page    query     int     false  "Page number"  default(1)
// @Param        limit   query     int     false  "Page size"    default(20)
// @Success      200     {object}  main.CourierListResponse
// @Failure      400     {object}  main.ErrorResponse
// @Failure      422     {object}  main.ErrorResponse
// @Failure      500     {object}  main.ErrorResponse
// @Router       /v1/couriers [get]
func listCouriersDoc() {}

// createCourierDoc godoc
// @Summary      Register a courier (Spec-First Contract)
// @Description  Registers a new courier with a validated Ethiopian phone number, vehicle type, and delivery zone.
// @Tags         couriers
// @Accept       json
// @Produce      json
// @Param        request  body      main.CreateCourierRequest  true  "Courier registration payload"
// @Success      201      {object}  main.CourierResponse
// @Failure      400      {object}  main.ErrorResponse
// @Failure      409      {object}  main.ErrorResponse
// @Failure      422      {object}  main.ErrorResponse
// @Failure      500      {object}  main.ErrorResponse
// @Router       /v1/couriers [post]
func createCourierDoc() {}

// updateCourierDoc godoc
// @Summary      Update courier status or zone (Spec-First Contract)
// @Description  Partially updates a courier's status or assigned delivery zone.
// @Tags         couriers
// @Accept       json
// @Produce      json
// @Param        id       path      string                     true  "Courier ID"
// @Param        request  body      main.UpdateCourierRequest  true  "Partial courier update payload"
// @Success      200      {object}  main.CourierResponse
// @Failure      400      {object}  main.ErrorResponse
// @Failure      404      {object}  main.ErrorResponse
// @Failure      409      {object}  main.ErrorResponse
// @Failure      422      {object}  main.ErrorResponse
// @Failure      500      {object}  main.ErrorResponse
// @Router       /v1/couriers/{id} [patch]
func updateCourierDoc() {}
