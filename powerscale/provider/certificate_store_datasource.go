/*
Copyright (c) 2026 Dell Inc., or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/


Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package provider

import (
	"context"
	"fmt"

	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &CertificateStoreDataSource{}
	_ datasource.DataSourceWithConfigure = &CertificateStoreDataSource{}
)

// CertificateStoreDataSource lists the certificates of a OneFS certificate store.
type CertificateStoreDataSource struct {
	client   *client.Client
	store    helper.CertificateStore
	typeName string
}

// NewSyncIQServerCertificateDataSource lists the SyncIQ server certificates.
func NewSyncIQServerCertificateDataSource() datasource.DataSource {
	return &CertificateStoreDataSource{store: helper.SyncIQServerCertificates, typeName: "_synciq_server_certificate"}
}

// NewCertificateAuthorityDataSource lists the trusted certificate authorities.
func NewCertificateAuthorityDataSource() datasource.DataSource {
	return &CertificateStoreDataSource{store: helper.CertificateAuthorities, typeName: "_certificate_authority"}
}

type certificateStoreItem struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Status      types.String `tfsdk:"status"`
	Subject     types.String `tfsdk:"subject"`
	Issuer      types.String `tfsdk:"issuer"`
	NotBefore   types.Int64  `tfsdk:"not_before"`
	NotAfter    types.Int64  `tfsdk:"not_after"`
}

type certificateStoreFilter struct {
	Name types.String `tfsdk:"name"`
}

type certificateStoreDataSourceModel struct {
	ID           types.String            `tfsdk:"id"`
	Certificates []certificateStoreItem  `tfsdk:"certificates"`
	Filter       *certificateStoreFilter `tfsdk:"filter"`
}

// Metadata describes the data source arguments.
func (d *CertificateStoreDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + d.typeName
}

// Schema describes the data source arguments.
func (d *CertificateStoreDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attr := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Description: desc, MarkdownDescription: desc, Computed: true}
	}
	num := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{Description: desc, MarkdownDescription: desc, Computed: true}
	}
	desc := "Lists the " + d.store.Kind + "s of the cluster."
	resp.Schema = schema.Schema{
		Description: desc, MarkdownDescription: desc,
		Attributes: map[string]schema.Attribute{
			"id": attr("Placeholder identifier."),
			"certificates": schema.ListNestedAttribute{
				Description: "The " + d.store.Kind + "s.", MarkdownDescription: "The " + d.store.Kind + "s.",
				Computed: true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"id":          attr("Identifier of the certificate (its SHA256 fingerprint)."),
					"name":        attr("Name of the certificate."),
					"description": attr("Description of the certificate."),
					"status":      attr("Status: valid, invalid, expired or expiring."),
					"subject":     attr("Subject of the certificate."),
					"issuer":      attr("Issuer of the certificate."),
					"not_before":  num("Start of validity, as a UNIX epoch."),
					"not_after":   num("End of validity, as a UNIX epoch."),
				}},
			},
		},
		Blocks: map[string]schema.Block{
			"filter": schema.SingleNestedBlock{
				Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{
						Description: "Only the certificate with this name.", MarkdownDescription: "Only the certificate with this name.",
						Optional: true,
					},
				},
			},
		},
	}
}

// Configure gets the client.
func (d *CertificateStoreDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData))
		return
	}
	d.client = c
}

// Read lists the certificates.
func (d *CertificateStoreDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m certificateStoreDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	all, err := d.store.List(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Error listing the "+d.store.Kinds, err.Error())
		return
	}
	m.ID = types.StringValue(d.typeName[1:])
	m.Certificates = []certificateStoreItem{}
	for _, c := range all {
		if m.Filter != nil && !m.Filter.Name.IsNull() && c.Name != m.Filter.Name.ValueString() {
			continue
		}
		m.Certificates = append(m.Certificates, certificateStoreItem{
			ID: types.StringValue(c.ID), Name: types.StringValue(c.Name), Description: types.StringValue(c.Description),
			Status: types.StringValue(c.Status), Subject: types.StringValue(c.Subject), Issuer: types.StringValue(c.Issuer),
			NotBefore: types.Int64Value(c.NotBefore), NotAfter: types.Int64Value(c.NotAfter),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
