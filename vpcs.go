package cloudxino

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// VPCsService manages VPCs (/v1/vpcs): private networks that join CC2 servers of one region.
// VPCs are free. While the platform has them switched off, Create answers 501.
type VPCsService struct{ c *Client }

// VPC is a private network. Members is only filled by Get, Create and Update.
type VPC struct {
	Id            string      `json:"id"`
	Name          string      `json:"name"`
	Description   *string     `json:"description"`
	Region        string      `json:"region"`
	IpRange       string      `json:"ip_range"`
	Status        string      `json:"status"`
	IsDefault     bool        `json:"is_default"`
	FirewallAllow bool        `json:"firewall_allow"`
	ProjectId     *string     `json:"project_id"`
	MemberCount   int         `json:"member_count"`
	CreatedAt     *string     `json:"created_at"`
	Members       []VPCMember `json:"members,omitempty"`
}

// VPCMember is a server in a VPC and its private address there.
type VPCMember struct {
	Id        string  `json:"id"`
	Name      string  `json:"name"`
	Status    string  `json:"status"`
	IpAddress *string `json:"ip_address"`
	PrivateIp *string `json:"private_ip"`
}

// ListVPCsOptions narrows List to one region.
type ListVPCsOptions struct {
	Region string
}

func (s *VPCsService) List(ctx context.Context, opts *ListVPCsOptions) ([]VPC, error) {
	q := url.Values{}
	if opts != nil && opts.Region != "" {
		q.Set("region", opts.Region)
	}
	return getList[VPC](ctx, s.c, "/v1/vpcs", q)
}

// Get answers the VPC with its members.
func (s *VPCsService) Get(ctx context.Context, id string) (*VPC, error) {
	return getOne[VPC](ctx, s.c, "/v1/vpcs"+p(id))
}

// Create makes a VPC. An empty Region means the default region, an empty IpRange a free /20,
// an empty ProjectId the Default project.
func (s *VPCsService) Create(ctx context.Context, req CreateVPCRequest, idempotencyKey ...string) (*VPC, error) {
	return send[VPC](ctx, s.c, http.MethodPost, "/v1/vpcs", req, idempotencyKey)
}

// Update renames the VPC, changes its description, or whether member servers' Cloud Firewalls
// let traffic from the VPC in (FirewallAllow).
func (s *VPCsService) Update(ctx context.Context, id string, req UpdateVPCRequest) (*VPC, error) {
	return send[VPC](ctx, s.c, http.MethodPatch, "/v1/vpcs"+p(id), req, nil)
}

// Delete removes an empty VPC; 409 (conflict) while servers are still in it.
func (s *VPCsService) Delete(ctx context.Context, id string) error {
	return del(ctx, s.c, "/v1/vpcs"+p(id))
}

// Options answers whether VPCs can be created and a free ip_range to start from.
func (s *VPCsService) Options(ctx context.Context) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, request{method: http.MethodGet, path: "/v1/vpcs/options"}, &out)
	return out, err
}
