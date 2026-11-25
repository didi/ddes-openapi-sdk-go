package v1

// ApprovalListRequest struct for ApprovalListRequest
type ApprovalListRequest struct {
	ClientId             *string `json:"client_id,omitempty"`              // 申请应用时分配的AppKey
	AccessToken          *string `json:"access_token,omitempty"`           // 授权后的access token
	Timestamp            *int64  `json:"timestamp,omitempty"`              // 当前时间戳(精确到秒级)
	CompanyId            *string `json:"company_id,omitempty"`             // 企业ID
	Sign                 *string `json:"sign,omitempty"`                   // 签名
	SearchTime           *string `json:"search_time,omitempty"`            // 时间传参，值为JSON字符串：{"type":"create_time","start_time":"yyyy-MM-dd HH:mm:ss","end_time":"yyyy-MM-dd HH:mm:ss"}
	Applicant            *string `json:"applicant,omitempty"`              // 提单人，值为JSON字符串：{"type":"employee_number|phone|email","value":"xxx"}
	PageSize             *int32  `json:"page_size,omitempty"`              // 每页条数 1~100
	NextToken            *string `json:"next_token,omitempty"`             // 翻页游标，首页不传；空串表示无下一页
	PageNum              *int32  `json:"page_num,omitempty"`               // 页码 ≥1；与page_size同传进页码模式，与next_token/query_sub_company=1互斥
	QuerySubCompany      *int32  `json:"query_sub_company,omitempty"`      // 是否查询下级公司，1=是 0=否，默认0
	TaxpayerNo           *string `json:"taxpayer_no,omitempty"`            // 税号
	BelongEnterpriseName *string `json:"belong_enterprise_name,omitempty"` // 归属企业名称
}

// ApprovalListRequestBuilder 结构体
type ApprovalListRequestBuilder struct {
	approvalListRequest *ApprovalListRequest
}

// NewApprovalListRequestBuilder 构造器
func NewApprovalListRequestBuilder() *ApprovalListRequestBuilder {
	builder := &ApprovalListRequestBuilder{
		approvalListRequest: &ApprovalListRequest{},
	}
	return builder
}

// Build 构造
func (builder *ApprovalListRequestBuilder) Build() *ApprovalListRequest {
	req := builder.approvalListRequest
	return req
}

// ClientId 申请应用时分配的AppKey
func (builder *ApprovalListRequestBuilder) ClientId(clientid string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.ClientId = &clientid
	return builder
}

// AccessToken 授权后的access token
func (builder *ApprovalListRequestBuilder) AccessToken(accesstoken string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.AccessToken = &accesstoken
	return builder
}

// Timestamp 当前时间戳(精确到秒级)
func (builder *ApprovalListRequestBuilder) Timestamp(timestamp int64) *ApprovalListRequestBuilder {
	builder.approvalListRequest.Timestamp = &timestamp
	return builder
}

// CompanyId 企业ID
func (builder *ApprovalListRequestBuilder) CompanyId(companyid string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.CompanyId = &companyid
	return builder
}

// Sign 签名
func (builder *ApprovalListRequestBuilder) Sign(sign string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.Sign = &sign
	return builder
}

// SearchTime 时间传参，值为JSON字符串：{"type":"create_time","start_time":"yyyy-MM-dd HH:mm:ss","end_time":"yyyy-MM-dd HH:mm:ss"}
func (builder *ApprovalListRequestBuilder) SearchTime(searchtime string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.SearchTime = &searchtime
	return builder
}

// Applicant 提单人，值为JSON字符串：{"type":"employee_number|phone|email","value":"xxx"}
func (builder *ApprovalListRequestBuilder) Applicant(applicant string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.Applicant = &applicant
	return builder
}

// PageSize 每页条数 1~100
func (builder *ApprovalListRequestBuilder) PageSize(pagesize int32) *ApprovalListRequestBuilder {
	builder.approvalListRequest.PageSize = &pagesize
	return builder
}

// NextToken 翻页游标，首页不传；空串表示无下一页
func (builder *ApprovalListRequestBuilder) NextToken(nexttoken string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.NextToken = &nexttoken
	return builder
}

// PageNum 页码 ≥1；与page_size同传进页码模式，与next_token/query_sub_company=1互斥
func (builder *ApprovalListRequestBuilder) PageNum(pagenum int32) *ApprovalListRequestBuilder {
	builder.approvalListRequest.PageNum = &pagenum
	return builder
}

// QuerySubCompany 是否查询下级公司，1=是 0=否，默认0
func (builder *ApprovalListRequestBuilder) QuerySubCompany(querysubcompany int32) *ApprovalListRequestBuilder {
	builder.approvalListRequest.QuerySubCompany = &querysubcompany
	return builder
}

// TaxpayerNo 税号
func (builder *ApprovalListRequestBuilder) TaxpayerNo(taxpayerno string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.TaxpayerNo = &taxpayerno
	return builder
}

// BelongEnterpriseName 归属企业名称
func (builder *ApprovalListRequestBuilder) BelongEnterpriseName(belongenterprisename string) *ApprovalListRequestBuilder {
	builder.approvalListRequest.BelongEnterpriseName = &belongenterprisename
	return builder
}
