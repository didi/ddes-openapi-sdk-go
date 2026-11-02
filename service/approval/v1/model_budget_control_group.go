package v1

// BudgetControlGroup 预算管控集合：同时支持申请单维度(travel_budget)、分组维度(group_travel_budget)与跨申请单维度(out_trip_travel_budget)预算管控；
// 各槽位互相独立，服务端对未配置的槽位省略不返回。
type BudgetControlGroup struct {
	TravelBudget        *TravelBudget        `json:"travel_budget,omitempty"`       // 申请单维度预算（budget_type=1），字段格式与原 travel_budget 一致，但 budget_amount 必须大于 0
	GroupTravelBudget   []TravelBudget       `json:"group_travel_budget,omitempty"` // 分组预算维度列表，元素字段与 travel_budget 一致
	OutTripTravelBudget *OutTripTravelBudget `json:"out_trip_travel_budget,omitempty"`
}

// OutTripTravelBudget 跨申请单预算（budget_control_group.out_trip_travel_budget）
type OutTripTravelBudget struct {
	BudgetAmount *int32 `json:"budget_amount,omitempty"` // 预算金额，单位：分（整数，不支持小数）；必须大于 0 的正整数，0 与负数非法
	BudgetType   *int32 `json:"budget_type,omitempty"`   // 预算类型，2=跨申请单维度
}

type BudgetControlGroupBuilder struct {
	travelBudget        TravelBudget
	travelBudgetSet     bool
	groupTravelBudget   []TravelBudget
	groupTravelBudgetSet bool
	outTripTravelBudget OutTripTravelBudget
	outTripTravelBudgetSet bool
}

func NewBudgetControlGroupBuilder() *BudgetControlGroupBuilder {
	return &BudgetControlGroupBuilder{}
}
func (builder *BudgetControlGroupBuilder) TravelBudget(travelBudget TravelBudget) *BudgetControlGroupBuilder {
	builder.travelBudget = travelBudget
	builder.travelBudgetSet = true
	return builder
}
func (builder *BudgetControlGroupBuilder) GroupTravelBudget(groupTravelBudget []TravelBudget) *BudgetControlGroupBuilder {
	builder.groupTravelBudget = groupTravelBudget
	builder.groupTravelBudgetSet = true
	return builder
}
func (builder *BudgetControlGroupBuilder) OutTripTravelBudget(outTripTravelBudget OutTripTravelBudget) *BudgetControlGroupBuilder {
	builder.outTripTravelBudget = outTripTravelBudget
	builder.outTripTravelBudgetSet = true
	return builder
}

func (builder *BudgetControlGroupBuilder) Build() *BudgetControlGroup {
	data := &BudgetControlGroup{}
	if builder.travelBudgetSet {
		data.TravelBudget = &builder.travelBudget
	}
	if builder.groupTravelBudgetSet {
		data.GroupTravelBudget = builder.groupTravelBudget
	}
	if builder.outTripTravelBudgetSet {
		data.OutTripTravelBudget = &builder.outTripTravelBudget
	}
	return data
}

type OutTripTravelBudgetBuilder struct {
	budgetAmount    int32
	budgetAmountSet bool
	budgetType      int32
	budgetTypeSet   bool
}

func NewOutTripTravelBudgetBuilder() *OutTripTravelBudgetBuilder {
	return &OutTripTravelBudgetBuilder{}
}
func (builder *OutTripTravelBudgetBuilder) BudgetAmount(budgetAmount int32) *OutTripTravelBudgetBuilder {
	builder.budgetAmount = budgetAmount
	builder.budgetAmountSet = true
	return builder
}
func (builder *OutTripTravelBudgetBuilder) BudgetType(budgetType int32) *OutTripTravelBudgetBuilder {
	builder.budgetType = budgetType
	builder.budgetTypeSet = true
	return builder
}

func (builder *OutTripTravelBudgetBuilder) Build() *OutTripTravelBudget {
	data := &OutTripTravelBudget{}
	if builder.budgetAmountSet {
		data.BudgetAmount = &builder.budgetAmount
	}
	if builder.budgetTypeSet {
		data.BudgetType = &builder.budgetType
	}
	return data
}
