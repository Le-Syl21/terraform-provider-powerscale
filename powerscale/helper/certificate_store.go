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

package helper

import (
	"context"
	powerscale "dell/powerscale-go-client"
	"fmt"

	"terraform-provider-powerscale/client"
)

// CertificateInfo is what OneFS reports for an installed certificate, whatever the store.
type CertificateInfo struct {
	ID          string
	Name        string
	Description string
	Status      string
	Subject     string
	Issuer      string
	NotBefore   int64
	NotAfter    int64
}

// CertificateImport is a request to install a certificate from files on the cluster file system.
type CertificateImport struct {
	Path        string
	KeyPath     string
	KeyPassword *string
	Name        *string
	Description *string
}

// CertificateStore gives one access to the OneFS certificate stores that share the same shape: a certificate is
// imported from a path on /ifs, then only its name and description can change.
type CertificateStore struct {
	// Kind names the store in messages, e.g. "SyncIQ server certificate".
	Kind string
	// Kinds is the plural of Kind, for messages.
	Kinds  string
	List   func(ctx context.Context, c *client.Client) ([]CertificateInfo, error)
	Get    func(ctx context.Context, c *client.Client, id string) (*CertificateInfo, error)
	Create func(ctx context.Context, c *client.Client, req CertificateImport) (string, error)
	Update func(ctx context.Context, c *client.Client, id string, name, description *string) error
	Delete func(ctx context.Context, c *client.Client, id string) error
}

// FindByName returns the certificate with this name, or nil.
func (s CertificateStore) FindByName(ctx context.Context, c *client.Client, name string) (*CertificateInfo, error) {
	all, err := s.List(ctx, c)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].Name == name {
			return &all[i], nil
		}
	}
	return nil, nil
}

func syslogCertificateInfo(in powerscale.V16CertificatesSyslogCertificate) CertificateInfo {
	return CertificateInfo{ID: in.Id, Name: in.Name, Description: in.Description, Status: in.Status,
		Subject: in.Subject, Issuer: in.Issuer, NotBefore: int64(in.NotBefore), NotAfter: int64(in.NotAfter)}
}

func serverCertificateInfo(in powerscale.V4CertificateServerCertificate) CertificateInfo {
	return CertificateInfo{ID: in.Id, Name: in.Name, Description: in.Description, Status: in.Status,
		Subject: in.Subject, Issuer: in.Issuer, NotBefore: int64(in.NotBefore), NotAfter: int64(in.NotAfter)}
}

func apiError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", GetErrorString(err, ""))
}

// SyncIQServerCertificates is the store of the certificates this cluster presents to its SyncIQ peers
// (isi sync certificates server).
var SyncIQServerCertificates = CertificateStore{
	Kind:  "SyncIQ server certificate",
	Kinds: "SyncIQ server certificates",
	List: func(ctx context.Context, c *client.Client) ([]CertificateInfo, error) {
		var out []CertificateInfo
		req := c.PscaleOpenAPIClient.SyncApi.ListSyncv7CertificatesServer(ctx)
		for {
			resp, _, err := req.Execute()
			if err != nil {
				return nil, apiError(err)
			}
			for _, x := range resp.Certificates {
				out = append(out, serverCertificateInfo(x))
			}
			if resp.Resume == nil || *resp.Resume == "" {
				return out, nil
			}
			req = c.PscaleOpenAPIClient.SyncApi.ListSyncv7CertificatesServer(ctx).Resume(*resp.Resume)
		}
	},
	Get: func(ctx context.Context, c *client.Client, id string) (*CertificateInfo, error) {
		resp, _, err := c.PscaleOpenAPIClient.SyncApi.GetSyncv7CertificatesServerById(ctx, id).Execute()
		if err != nil {
			return nil, apiError(err)
		}
		if len(resp.Certificates) == 0 {
			return nil, fmt.Errorf("SyncIQ server certificate %s: empty answer", id)
		}
		info := serverCertificateInfo(resp.Certificates[0])
		return &info, nil
	},
	Create: func(ctx context.Context, c *client.Client, r CertificateImport) (string, error) {
		resp, _, err := c.PscaleOpenAPIClient.SyncApi.CreateSyncv7CertificatesServerItem(ctx).V7CertificatesServerItem(
			powerscale.V16CertificatesSyslogItem{CertificatePath: r.Path, CertificateKeyPath: r.KeyPath,
				CertificateKeyPassword: r.KeyPassword, Name: r.Name, Description: r.Description}).Execute()
		if err != nil {
			return "", apiError(err)
		}
		return resp.Id, nil
	},
	Update: func(ctx context.Context, c *client.Client, id string, name, description *string) error {
		_, err := c.PscaleOpenAPIClient.SyncApi.UpdateSyncv7CertificatesServerById(ctx, id).V7CertificatesServerIdParams(
			powerscale.V16CertificatesSyslogIdParams{Name: name, Description: description}).Execute()
		return apiError(err)
	},
	Delete: func(ctx context.Context, c *client.Client, id string) error {
		_, err := c.PscaleOpenAPIClient.SyncApi.DeleteSyncv7CertificatesServerById(ctx, id).Execute()
		return apiError(err)
	},
}

// CertificateAuthorities is the cluster-wide store of trusted certificate authorities (isi certificate authority).
var CertificateAuthorities = CertificateStore{
	Kind:  "certificate authority",
	Kinds: "certificate authorities",
	List: func(ctx context.Context, c *client.Client) ([]CertificateInfo, error) {
		var out []CertificateInfo
		req := c.PscaleOpenAPIClient.CertificateApi.ListCertificatev7CertificateAuthority(ctx)
		for {
			resp, _, err := req.Execute()
			if err != nil {
				return nil, apiError(err)
			}
			for _, x := range resp.Certificates {
				out = append(out, syslogCertificateInfo(x))
			}
			if resp.Resume == nil || *resp.Resume == "" {
				return out, nil
			}
			req = c.PscaleOpenAPIClient.CertificateApi.ListCertificatev7CertificateAuthority(ctx).Resume(*resp.Resume)
		}
	},
	Get: func(ctx context.Context, c *client.Client, id string) (*CertificateInfo, error) {
		resp, _, err := c.PscaleOpenAPIClient.CertificateApi.GetCertificatev7CertificateAuthorityById(ctx, id).Execute()
		if err != nil {
			return nil, apiError(err)
		}
		if len(resp.Certificates) == 0 {
			return nil, fmt.Errorf("certificate authority %s: empty answer", id)
		}
		info := syslogCertificateInfo(resp.Certificates[0])
		return &info, nil
	},
	Create: func(ctx context.Context, c *client.Client, r CertificateImport) (string, error) {
		resp, _, err := c.PscaleOpenAPIClient.CertificateApi.CreateCertificatev7CertificateAuthorityItem(ctx).V7CertificateAuthorityItem(
			powerscale.V7CertificateAuthorityItem{CertificatePath: r.Path, Name: r.Name, Description: r.Description}).Execute()
		if err != nil {
			return "", apiError(err)
		}
		return resp.Id, nil
	},
	Update: func(ctx context.Context, c *client.Client, id string, name, description *string) error {
		_, err := c.PscaleOpenAPIClient.CertificateApi.UpdateCertificatev7CertificateAuthorityById(ctx, id).V7CertificateAuthorityIdParams(
			powerscale.V16CertificatesSyslogIdParams{Name: name, Description: description}).Execute()
		return apiError(err)
	},
	Delete: func(ctx context.Context, c *client.Client, id string) error {
		_, err := c.PscaleOpenAPIClient.CertificateApi.DeleteCertificatev7CertificateAuthorityById(ctx, id).Execute()
		return apiError(err)
	},
}
