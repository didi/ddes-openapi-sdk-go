package v1

// ApprovalListReply struct for ApprovalListReply
type ApprovalListReply struct {
	ApprovalList []ApprovalListItem `json:"approval_list,omitempty"` // 申请单号列表，无结果时为空列表
	Total        *int64             `json:"total,omitempty"`         // 符合条件的真实唯一总数
	NextToken    *string            `json:"next_token,omitempty"`    // 下一页游标，空串表示无下一页
}

// ApprovalListItem struct for ApprovalListItem
type ApprovalListItem struct {
	ApprovalId *string `json:"approval_id,omitempty"` // 申请单号（与申请单详情查询接口入参同口径）
}

// ApprovalListItemBuilder 结构体
type ApprovalListItemBuilder struct {
	approvalListItem *ApprovalListItem
}

// NewApprovalListItemBuilder 构造器
func NewApprovalListItemBuilder() *ApprovalListItemBuilder {
	builder := &ApprovalListItemBuilder{
		approvalListItem: &ApprovalListItem{},
	}
	return builder
}

// Build 构造
func (builder *ApprovalListItemBuilder) Build() *ApprovalListItem {
	item := builder.approvalListItem
	return item
}

// ApprovalId 申请单号（与申请单详情查询接口入参同口径）
func (builder *ApprovalListItemBuilder) ApprovalId(approvalid string) *ApprovalListItemBuilder {
	builder.approvalListItem.ApprovalId = &approvalid
	return builder
}
