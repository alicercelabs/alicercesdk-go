package alicercelabs

// One test per API method — every endpoint the SDK exposes gets a route
// and a real HTTP request through httptest.Server. client_test.go covers
// the request/error-handling machinery itself (auth header, error
// mapping, retry-after) — this file is just breadth: 62 methods, 62
// checks that the right verb hits the right path and unwraps the right
// field.

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// ---- ip ----

func TestIPLookup(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ip/8.8.8.8"] = envelopeJSON(t, map[string]any{
		"ip": "8.8.8.8", "version": 4, "scope": "public", "routable": true,
		"location": map[string]any{"country": map[string]any{"code": "US", "name": "United States"}},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.IP.Lookup(context.Background(), "8.8.8.8", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Location == nil || result.Location.Country == nil || result.Location.Country.Code != "US" {
		t.Errorf("got %+v", result)
	}
}

func TestIPSelf(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ip/self"] = envelopeJSON(t, map[string]any{"ip": "203.0.113.9", "version": 4, "scope": "public", "routable": true})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.IP.Self(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.IP != "203.0.113.9" {
		t.Errorf("got %+v", result)
	}
}

func TestIPBatch(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/ip/batch"] = envelopeJSON(t, map[string]any{
		"results": []map[string]any{
			{"ip": "8.8.8.8", "success": true, "data": map[string]any{"ip": "8.8.8.8", "version": 4, "scope": "public", "routable": true}},
			{"ip": "not-an-ip", "success": false, "error": map[string]any{"code": "INVALID_IP", "message": "invalid IP address format"}},
		},
	})

	c := New("tok", WithAPIBase(srv.URL))
	results, err := c.IP.Batch(context.Background(), []string{"8.8.8.8", "not-an-ip"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || !results[0].Success || results[1].Success {
		t.Errorf("got %+v", results)
	}
}

// ---- cnpj ----

func TestCNPJGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cnpj/33683111000280"] = envelopeJSON(t, map[string]any{
		"cnpj": "33683111000280", "razao_social": "SERVICO FEDERAL DE PROCESSAMENTO DE DADOS (SERPRO)",
		"meta": map[string]any{"fonte": "local"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CNPJ.Get(context.Background(), "33683111000280")
	if err != nil {
		t.Fatal(err)
	}
	if result.RazaoSocial != "SERVICO FEDERAL DE PROCESSAMENTO DE DADOS (SERPRO)" || result.Meta.Fonte != "local" {
		t.Errorf("got %+v", result)
	}
}

func TestCNPJGetStripsPunctuationKeepsLetters(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	cases := map[string]string{
		"33.683.111/0002-80": "/api/v1/cnpj/33683111000280",
		"12.ABC.345/01DE-35": "/api/v1/cnpj/12ABC34501DE35",
		"12.abc.345/01de-35": "/api/v1/cnpj/12abc34501de35",
	}
	for _, path := range cases {
		routes["GET "+path] = envelopeJSON(t, map[string]any{"cnpj": "x", "meta": map[string]any{"fonte": "local"}})
	}
	c := New("tok", WithAPIBase(srv.URL))
	for in := range cases {
		if _, err := c.CNPJ.Get(context.Background(), in); err != nil {
			t.Errorf("%s: %v", in, err)
		}
	}
}

// ---- cpf ----

func TestCPFGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cpf/10723555079"] = envelopeJSON(t, map[string]any{
		"cpf": "10723555079", "valido": true, "regiao_fiscal": 0, "estados": []string{"RS"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CPF.Get(context.Background(), "10723555079")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valido || result.RegiaoFiscal != 0 || len(result.Estados) != 1 || result.Estados[0] != "RS" {
		t.Errorf("got %+v", result)
	}
}

// ---- feriados ----

func TestFeriadosList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/feriados/2026"] = envelopeJSON(t, []map[string]any{
		{"data": "2026-01-01", "nome": "Confraternização Universal", "tipo": "fixo"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Feriados.List(context.Background(), 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Data != "2026-01-01" {
		t.Errorf("got %+v", result)
	}
}

// ---- dias uteis ----

func TestDiasUteisCount(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/diasuteis"] = envelopeJSON(t, map[string]any{
		"dias_uteis": []string{"2026-01-02", "2026-01-05"}, "total": 2,
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.DiasUteis.Count(context.Background(), "2026-01-01", "2026-01-05", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 2 {
		t.Errorf("got %+v", result)
	}
}

// ---- isbn ----

func TestISBNGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/isbn/9788545702870"] = envelopeJSON(t, map[string]any{
		"isbn": "9788545702870", "titulo": "Akira vol. 1", "meta": map[string]any{"fonte": "open-library"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.ISBN.Get(context.Background(), "9788545702870")
	if err != nil {
		t.Fatal(err)
	}
	if result.Titulo != "Akira vol. 1" || result.Meta.Fonte != "open-library" {
		t.Errorf("got %+v", result)
	}
}

// ---- ibge ----

func TestIBGEEstado(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ibge/uf/SP"] = envelopeJSON(t, map[string]any{
		"id": 35, "sigla": "SP", "nome": "São Paulo",
		"regiao": map[string]any{"id": 3, "sigla": "SE", "nome": "Sudeste"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.IBGE.Estado(context.Background(), "SP")
	if err != nil {
		t.Fatal(err)
	}
	if result.Nome != "São Paulo" || result.Regiao.Sigla != "SE" {
		t.Errorf("got %+v", result)
	}
}

func TestIBGEMunicipios(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ibge/municipios/SP"] = envelopeJSON(t, []map[string]any{
		{"codigo_ibge": 3550308, "nome": "São Paulo", "uf": "SP"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.IBGE.Municipios(context.Background(), "SP")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Nome != "São Paulo" {
		t.Errorf("got %+v", result)
	}
}

// ---- bancos ----

func TestBancosGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/bancos/1"] = envelopeJSON(t, map[string]any{
		"ispb": "00000000", "codigo": "1", "nome": "BCO DO BRASIL S.A.", "participa_compe": true,
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Bancos.Get(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Nome != "BCO DO BRASIL S.A." || !result.ParticipaCompe {
		t.Errorf("got %+v", result)
	}
}

// ---- ncm ----

func TestNCMGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ncm/33051000"] = envelopeJSON(t, map[string]any{
		"codigo": "3305.10.00", "descricao": "- Xampus",
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.NCM.Get(context.Background(), "33051000")
	if err != nil {
		t.Fatal(err)
	}
	if result.Descricao != "- Xampus" {
		t.Errorf("got %+v", result)
	}
}

// ---- oms ----

func TestOMSCID10(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/oms/cid10/A00.0"] = envelopeJSON(t, map[string]any{
		"codigo": "A00.0", "nome": "Cólera devida a Vibrio cholerae 01, biótipo cholerae",
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.OMS.CID10(context.Background(), "A00.0")
	if err != nil {
		t.Fatal(err)
	}
	if result.Nome == "" {
		t.Errorf("got %+v", result)
	}
}

// ---- cambio ----

func TestCambioGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cambio/USD/2026-08-25"] = envelopeJSON(t, map[string]any{
		"moeda": "USD", "data": "2026-08-25",
		"cotacoes": []map[string]any{{"cotacao_venda": 5.149, "tipo_boletim": "Fechamento PTAX"}},
		"meta":     map[string]any{"fonte": "bcb"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Cambio.Get(context.Background(), "USD", "2026-08-25")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cotacoes) != 1 || result.Meta.Fonte != "bcb" {
		t.Errorf("got %+v", result)
	}
}

func TestCambioMoedas(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cambio/moedas"] = envelopeJSON(t, []map[string]any{
		{"simbolo": "USD", "nome": "Dólar dos Estados Unidos", "tipo_moeda": "A"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Cambio.Moedas(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Simbolo != "USD" {
		t.Errorf("got %+v", result)
	}
}

// ---- taxas ----

func TestTaxasGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/taxas/selic"] = envelopeJSON(t, map[string]any{"nome": "selic", "valor": 14.25, "data": "2026-08-26"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Taxas.Get(context.Background(), "selic")
	if err != nil {
		t.Fatal(err)
	}
	if result.Valor != 14.25 {
		t.Errorf("got %+v", result)
	}
}

func TestTaxasSerie(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/taxas/igpm/serie"] = envelopeJSON(t, []map[string]any{
		{"data": "2026-05-01", "valor": 0.84},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Taxas.Serie(context.Background(), "igpm", "2026-05-01", "2026-06-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Errorf("got %+v", result)
	}
}

// ---- registrobr ----

func TestRegistroBRGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/registrobr/brasilapi.com.br"] = envelopeJSON(t, map[string]any{
		"dominio": "brasilapi.com.br", "disponivel": false, "meta": map[string]any{"fonte": "registro.br"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.RegistroBR.Get(context.Background(), "brasilapi.com.br")
	if err != nil {
		t.Fatal(err)
	}
	if result.Disponivel {
		t.Errorf("got %+v", result)
	}
}

// ---- pix ----

func TestPIXParticipantes(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/pix/participantes"] = envelopeJSON(t, []map[string]any{
		{"ispb": "00360305", "nome": "CAIXA ECONOMICA FEDERAL"},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.PIX.Participantes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Nome != "CAIXA ECONOMICA FEDERAL" {
		t.Errorf("got %+v", result)
	}
}

// ---- cep ----

func TestCEPGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cep/01310100"] = envelopeJSON(t, map[string]any{"cep": "01310100", "logradouro": "Avenida Paulista"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CEP.Get(context.Background(), "01310100", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Logradouro != "Avenida Paulista" {
		t.Errorf("got %+v", result)
	}
}

func TestCEPSearch(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cep/busca"] = envelopeJSON(t, []map[string]any{{"cep": "01310100"}})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CEP.Search(context.Background(), "SP", "São Paulo", "Avenida Paulista")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].CEP != "01310100" {
		t.Errorf("got %+v", result)
	}
}

func TestCEPCities(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cep/cidades"] = envelopeJSON(t, []string{"São Paulo", "Campinas"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CEP.Cities(context.Background(), "SP")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Errorf("got %+v", result)
	}
}

func TestCEPNeighborhoods(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cep/bairros"] = envelopeJSON(t, []string{"Bela Vista", "Jardins"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CEP.Neighborhoods(context.Background(), "SP", "São Paulo")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Errorf("got %+v", result)
	}
}

func TestCEPDistance(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cep/distance/01310100/13083010"] = envelopeJSON(t, map[string]any{"distance_km": 96.4})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CEP.Distance(context.Background(), "01310100", "13083010", false)
	if err != nil {
		t.Fatal(err)
	}
	if result.DistanceKM != 96.4 {
		t.Errorf("got %+v", result)
	}
}

func TestCEPBulk(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/cep/lote"] = envelopeJSON(t, []map[string]any{
		{"cep": "01310100", "endereco": map[string]any{"logradouro": "Avenida Paulista"}},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.CEP.Bulk(context.Background(), []string{"01310100"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Endereco == nil || result[0].Endereco.Logradouro != "Avenida Paulista" {
		t.Errorf("got %+v", result)
	}
}

// ---- dns ----

func TestDNSLookup(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/dns/exemplo.com"] = envelopeJSON(t, map[string]any{"domain": "exemplo.com"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.DNS.Lookup(context.Background(), "exemplo.com")
	if err != nil {
		t.Fatal(err)
	}
	if result.Domain != "exemplo.com" {
		t.Errorf("got %+v", result)
	}
}

// ---- email ----

func TestEmailVerify(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/email/verify"] = envelopeJSON(t, map[string]any{"email": "gente@exemplo.com", "valid": true})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Email.Verify(context.Background(), "gente@exemplo.com")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valid {
		t.Errorf("got %+v", result)
	}
}

// ---- ssl ----

func TestSSLCheck(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ssl/exemplo.com"] = envelopeJSON(t, map[string]any{"domain": "exemplo.com", "is_valid": true})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.SSL.Check(context.Background(), "exemplo.com")
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsValid {
		t.Errorf("got %+v", result)
	}
}

// ---- maps ----

func TestMapsGeocode(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/maps/geocode"] = envelopeJSON(t, map[string]any{"address": "Avenida Paulista, 1000", "lat": -23.56, "lon": -46.65})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Maps.Geocode(context.Background(), "Avenida Paulista, 1000")
	if err != nil {
		t.Fatal(err)
	}
	if result.Lat != -23.56 {
		t.Errorf("got %+v", result)
	}
}

func TestMapsReverse(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/maps/reverse"] = envelopeJSON(t, map[string]any{"address": "Avenida Paulista, 1000", "lat": -23.56, "lon": -46.65})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Maps.Reverse(context.Background(), -23.56, -46.65)
	if err != nil {
		t.Fatal(err)
	}
	if result.Address != "Avenida Paulista, 1000" {
		t.Errorf("got %+v", result)
	}
}

func TestMapsRoute(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/maps/route"] = envelopeJSON(t, map[string]any{"distance_km": 12.3, "duration_min": 25.0})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Maps.Route(context.Background(), "-23.56,-46.65", "-23.5,-46.6")
	if err != nil {
		t.Fatal(err)
	}
	if result.DurationMin != 25 {
		t.Errorf("got %+v", result)
	}
}

// ---- trust ----

func TestTrustCheckPassesCNPJQueryParam(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	var gotQuery string
	routes["GET /api/v1/trust/exemplo.com"] = func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		envelopeJSON(t, map[string]any{"score": 90})(w, r)
	}

	c := New("tok", WithAPIBase(srv.URL))
	if _, err := c.Trust.Check(context.Background(), "exemplo.com", "00000000000000"); err != nil {
		t.Fatal(err)
	}
	if gotQuery != "cnpj=00000000000000" {
		t.Errorf("got query=%q", gotQuery)
	}
}

// ---- kv ----

func TestKVList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/kv"] = envelopeJSON(t, map[string]any{"keys": []string{"tema"}, "next_cursor": 0, "total": 1})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.KV.List(context.Background(), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Keys) != 1 {
		t.Errorf("got %+v", result)
	}
}

func TestKVPutThenGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["PUT /api/v1/kv/tema"] = envelopeJSON(t, map[string]any{"message": "gravado"})
	routes["GET /api/v1/kv/tema"] = envelopeJSON(t, map[string]any{"key": "tema", "value": "escuro"})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.KV.Put(context.Background(), "tema", "escuro", 0); err != nil {
		t.Fatal(err)
	}
	value, err := c.KV.Get(context.Background(), "tema")
	if err != nil {
		t.Fatal(err)
	}
	if value != "escuro" {
		t.Errorf("got value=%q", value)
	}
}

func TestKVDelete(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/kv/tema"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.KV.Delete(context.Background(), "tema"); err != nil {
		t.Fatal(err)
	}
}

// ---- queue ----

func TestQueuePush(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/queue/fila/push"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Queue.Push(context.Background(), "fila", "pedido-123"); err != nil {
		t.Fatal(err)
	}
}

func TestQueuePullReturnsNotOKOnEmpty(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/queue/fila/pull"] = errorJSON(http.StatusNotFound, "fila vazia")

	c := New("tok", WithAPIBase(srv.URL))
	message, ok, err := c.Queue.Pull(context.Background(), "fila", 0)
	if err != nil {
		t.Fatal(err)
	}
	if ok || message != "" {
		t.Errorf("got message=%q ok=%v, want empty/false", message, ok)
	}
}

func TestQueueStats(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/queue/fila/stats"] = envelopeJSON(t, map[string]any{"name": "fila", "depth": 3})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Queue.Stats(context.Background(), "fila")
	if err != nil {
		t.Fatal(err)
	}
	if result.Depth != 3 {
		t.Errorf("got %+v", result)
	}
}

func TestQueueDelete(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/queue/fila"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Queue.Delete(context.Background(), "fila"); err != nil {
		t.Fatal(err)
	}
}

// ---- edgedb ----

func TestEdgeDBList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/edgedb"] = envelopeJSON(t, map[string]any{"databases": []map[string]any{{"name": "meubanco", "size_bytes": 4096}}})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.EdgeDB.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Name != "meubanco" {
		t.Errorf("got %+v", result)
	}
}

func TestEdgeDBQuery(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/edgedb/meubanco/query"] = envelopeJSON(t, map[string]any{
		"columns": []string{"id", "nome"},
		"rows":    [][]any{{1, "Fulano"}},
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.EdgeDB.Query(context.Background(), "meubanco", "SELECT * FROM t", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Columns) != 2 || len(result.Rows) != 1 {
		t.Errorf("got %+v", result)
	}
}

func TestEdgeDBDelete(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/edgedb/meubanco"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.EdgeDB.Delete(context.Background(), "meubanco"); err != nil {
		t.Fatal(err)
	}
}

// ---- cron ----

func TestCronCreate(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/cron/jobs"] = envelopeJSON(t, map[string]any{"id": "1", "name": "job"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Cron.Create(context.Background(), CronJob{"name": "job", "schedule": "@daily"})
	if err != nil {
		t.Fatal(err)
	}
	if result["id"] != "1" {
		t.Errorf("got %+v", result)
	}
}

func TestCronList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cron/jobs"] = envelopeJSON(t, []map[string]any{{"id": "1", "name": "job"}})

	c := New("tok", WithAPIBase(srv.URL))
	jobs, err := c.Cron.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || jobs[0]["name"] != "job" {
		t.Errorf("got %+v", jobs)
	}
}

func TestCronGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cron/jobs/1"] = envelopeJSON(t, map[string]any{"id": "1", "name": "job"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Cron.Get(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if result["id"] != "1" {
		t.Errorf("got %+v", result)
	}
}

func TestCronUpdate(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["PUT /api/v1/cron/jobs/1"] = envelopeJSON(t, map[string]any{"id": "1", "name": "job-renomeado"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Cron.Update(context.Background(), "1", CronJob{"name": "job-renomeado"})
	if err != nil {
		t.Fatal(err)
	}
	if result["name"] != "job-renomeado" {
		t.Errorf("got %+v", result)
	}
}

func TestCronDelete(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/cron/jobs/1"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Cron.Delete(context.Background(), "1"); err != nil {
		t.Fatal(err)
	}
}

func TestCronTrigger(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/cron/jobs/1/trigger"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Cron.Trigger(context.Background(), "1"); err != nil {
		t.Fatal(err)
	}
}

func TestCronWorkerStatus(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/cron/worker/status"] = envelopeJSON(t, map[string]any{"running": true})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Cron.WorkerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result["running"] != true {
		t.Errorf("got %+v", result)
	}
}

func TestCronWorkerStart(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/cron/worker/start"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Cron.WorkerStart(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCronWorkerStop(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/cron/worker/stop"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Cron.WorkerStop(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// ---- uptime ----

func TestUpTimeCreate(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/uptime/monitors"] = envelopeJSON(t, map[string]any{"id": "1", "url": "https://exemplo.com"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.UpTime.Create(context.Background(), "https://exemplo.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result["id"] != "1" {
		t.Errorf("got %+v", result)
	}
}

func TestUpTimeList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/uptime/monitors"] = envelopeJSON(t, []map[string]any{{"id": "1", "url": "https://exemplo.com"}})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.UpTime.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Errorf("got %+v", result)
	}
}

func TestUpTimeGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/uptime/monitors/1"] = envelopeJSON(t, map[string]any{"id": "1", "url": "https://exemplo.com"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.UpTime.Get(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if result["url"] != "https://exemplo.com" {
		t.Errorf("got %+v", result)
	}
}

func TestUpTimeUpdate(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["PUT /api/v1/uptime/monitors/1"] = envelopeJSON(t, map[string]any{"id": "1", "interval_sec": 60})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.UpTime.Update(context.Background(), "1", UpTimeMonitor{"interval_sec": 60})
	if err != nil {
		t.Fatal(err)
	}
	if result["interval_sec"] != float64(60) {
		t.Errorf("got %+v", result)
	}
}

func TestUpTimeDelete(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/uptime/monitors/1"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.UpTime.Delete(context.Background(), "1"); err != nil {
		t.Fatal(err)
	}
}

func TestUpTimeChecks(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/uptime/monitors/1/checks"] = envelopeJSON(t, []map[string]any{{"status": 200}})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.UpTime.Checks(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Errorf("got %+v", result)
	}
}

func TestUpTimeWorkerStatus(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/uptime/worker/status"] = envelopeJSON(t, map[string]any{"running": true})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.UpTime.WorkerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result["running"] != true {
		t.Errorf("got %+v", result)
	}
}

func TestUpTimeWorkerStart(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/uptime/worker/start"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.UpTime.WorkerStart(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestUpTimeWorkerStop(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/uptime/worker/stop"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.UpTime.WorkerStop(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// ---- media ----

func TestQRCodeGenerateReturnsBinaryResponse(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/qrcode"] = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("\x89PNGfakepngbytes"))
	}

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.QRCode.Generate(context.Background(), "hello", 0)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Content) != "\x89PNGfakepngbytes" || result.ContentType != "image/png" {
		t.Errorf("got %+v", result)
	}
}

func TestQRCodePixReturnsBinaryResponseAndCopiaCola(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	var gotQuery string
	routes["GET /api/v1/qrcode/pix"] = func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("X-Pix-Copia-Cola", "00020101021126330014br.gov.bcb.pix...6304ABCD")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("\x89PNGfakepixbytes"))
	}

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.QRCode.Pix(context.Background(), PixParams{
		Chave: "11999999999", Nome: "Fulano", Cidade: "Sao Paulo", Valor: 10.5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Content) != "\x89PNGfakepixbytes" || result.ContentType != "image/png" {
		t.Errorf("got %+v", result)
	}
	if result.CopiaCola != "00020101021126330014br.gov.bcb.pix...6304ABCD" {
		t.Errorf("got CopiaCola=%q", result.CopiaCola)
	}
	if !strings.Contains(gotQuery, "chave=11999999999") || !strings.Contains(gotQuery, "valor=10.50") {
		t.Errorf("got query=%q", gotQuery)
	}
}

func TestImagemTransformRequiresExactlyOneSource(t *testing.T) {
	c := New("tok")
	if _, err := c.Imagem.Transform(context.Background(), nil, "", nil); err != ErrExactlyOneSource {
		t.Errorf("neither image nor url: got %v", err)
	}
	if _, err := c.Imagem.Transform(context.Background(), []byte("x"), "https://exemplo.com/a.png", nil); err != ErrExactlyOneSource {
		t.Errorf("both image and url: got %v", err)
	}
}

func TestImagemTransform(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/imagem/transform"] = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("fakejpegbytes"))
	}

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Imagem.Transform(context.Background(), nil, "https://exemplo.com/foto.jpg", url.Values{"resize": {"800x600"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.ContentType != "image/jpeg" {
		t.Errorf("got %+v", result)
	}
}

func TestImagemAnalyze(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/imagem/analyze"] = envelopeJSON(t, map[string]any{
		"width": 800, "height": 600, "format": "jpeg", "dominant_color": "#336699", "palette": []string{}, "blurhash": "abc",
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Imagem.Analyze(context.Background(), nil, "https://exemplo.com/foto.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if result.Width != 800 {
		t.Errorf("got %+v", result)
	}
}

func TestTemplatingInvoice(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/templating/invoice"] = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("%PDF-fake"))
	}

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Templating.Invoice(context.Background(), InvoiceRequest{
		Issuer:    InvoiceParty{Name: "Minha Empresa"},
		Recipient: InvoiceParty{Name: "Cliente Exemplo"},
		Items:     []InvoiceItem{{Description: "Consultoria", Quantity: 2, UnitPrice: 500}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ContentType != "application/pdf" {
		t.Errorf("got %+v", result)
	}
}

// ---- functions (compute) ----

func TestFunctionsList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/functions"] = envelopeJSON(t, map[string]any{"functions": []map[string]any{{"name": "minha", "size_bytes": 2048}}})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Functions.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Name != "minha" {
		t.Errorf("got %+v", result)
	}
}

func TestFunctionsGet(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/functions/minha"] = envelopeJSON(t, map[string]any{"name": "minha", "size_bytes": 2048})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Functions.Get(context.Background(), "minha")
	if err != nil {
		t.Fatal(err)
	}
	if result.SizeBytes != 2048 {
		t.Errorf("got %+v", result)
	}
}

func TestFunctionsDeploy(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["PUT /api/v1/functions/minha"] = envelopeJSON(t, map[string]any{"name": "minha", "size_bytes": 4096})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Functions.Deploy(context.Background(), "minha", []byte{0, 'a', 's', 'm'})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "minha" {
		t.Errorf("got %+v", result)
	}
}

func TestFunctionsDelete(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/functions/minha"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Functions.Delete(context.Background(), "minha"); err != nil {
		t.Fatal(err)
	}
}

func TestFunctionsInvokeReturnsBinaryResponse(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/functions/echo/invoke"] = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ola de volta"))
	}

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Functions.Invoke(context.Background(), "echo", []byte("ola"))
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Content) != "ola de volta" {
		t.Errorf("got content=%q", result.Content)
	}
}

// ---- auth ----

func TestAuthRegisterStoresTokenOnClient(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/user/register"] = envelopeJSON(t, map[string]any{
		"user":  map[string]any{"id": 1, "username": "voce"},
		"token": "new-token",
	})

	c := New("", WithAPIBase(srv.URL))
	if _, err := c.Auth.Register(context.Background(), "voce", "voce@exemplo.com", "senha1234"); err != nil {
		t.Fatal(err)
	}
	if c.APIKey != "new-token" {
		t.Errorf("got APIKey=%q, want new-token", c.APIKey)
	}
}

func TestAuthLoginStoresTokenOnClient(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/user/login"] = envelopeJSON(t, map[string]any{"token": "login-token"})

	c := New("", WithAPIBase(srv.URL))
	token, err := c.Auth.Login(context.Background(), "voce", "senha1234")
	if err != nil {
		t.Fatal(err)
	}
	if token != "login-token" || c.APIKey != "login-token" {
		t.Errorf("got token=%q APIKey=%q", token, c.APIKey)
	}
}

func TestAuthMe(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/user/me"] = envelopeJSON(t, map[string]any{"id": 1, "username": "voce", "email": "voce@exemplo.com", "role": "user"})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.Auth.Me(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Username != "voce" {
		t.Errorf("got %+v", result)
	}
}

func TestAuthDeleteAccount(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/user/me"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAPIBase(srv.URL))
	if err := c.Auth.DeleteAccount(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// ---- account ----

func TestAccountUsage(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/account/usage"] = envelopeJSON(t, []map[string]any{
		{"api": "cep", "operation": "lookup", "request_count": 42},
	})

	c := New("tok", WithAccountBase(srv.URL))
	rows, err := c.Account.Usage(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].RequestCount != 42 {
		t.Errorf("got %+v", rows)
	}
}

func TestAccountChangePassword(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/account/password"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAccountBase(srv.URL))
	if err := c.Account.ChangePassword(context.Background(), "senha-antiga", "senha-nova"); err != nil {
		t.Fatal(err)
	}
}

func TestAccountAPIKeysList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/account/apikeys"] = envelopeJSON(t, []map[string]any{{"id": 1, "name": "ci", "active": true}})

	c := New("tok", WithAccountBase(srv.URL))
	result, err := c.Account.APIKeys.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Name != "ci" {
		t.Errorf("got %+v", result)
	}
}

func TestAccountAPIKeysCreate(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/account/apikeys"] = envelopeJSON(t, map[string]any{
		"key":     "alk_raw",
		"api_key": map[string]any{"id": 1, "name": "ci"},
	})

	c := New("tok", WithAccountBase(srv.URL))
	result, err := c.Account.APIKeys.Create(context.Background(), "ci")
	if err != nil {
		t.Fatal(err)
	}
	if result.Key != "alk_raw" {
		t.Errorf("got %+v", result)
	}
}

func TestAccountAPIKeysRevoke(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["DELETE /api/v1/account/apikeys/1"] = envelopeJSON(t, map[string]any{})

	c := New("tok", WithAccountBase(srv.URL))
	if err := c.Account.APIKeys.Revoke(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}

// ---- pagination, new list endpoints, new fields ----

func TestCronListFollowsPagination(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	var offsets []string
	routes["GET /api/v1/cron/jobs"] = func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		offsets = append(offsets, q.Get("offset"))
		if q.Get("limit") != "200" {
			t.Errorf("got limit=%q, want 200", q.Get("limit"))
		}
		n := 200
		if q.Get("offset") == "200" {
			n = 5
		}
		jobs := make([]map[string]any, n)
		for i := range jobs {
			jobs[i] = map[string]any{"id": "x"}
		}
		envelopeJSON(t, jobs)(w, r)
	}

	c := New("tok", WithAPIBase(srv.URL))
	jobs, err := c.Cron.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 205 || strings.Join(offsets, ",") != ",200" {
		t.Errorf("got %d jobs, offsets %q", len(jobs), offsets)
	}
}

func TestCronListPage(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	var query url.Values
	routes["GET /api/v1/cron/jobs"] = func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query()
		envelopeJSON(t, []map[string]any{{"id": "1"}})(w, r)
	}

	c := New("tok", WithAPIBase(srv.URL))
	if _, err := c.Cron.ListPage(context.Background(), 10, 20); err != nil {
		t.Fatal(err)
	}
	if query.Get("limit") != "10" || query.Get("offset") != "20" {
		t.Errorf("got query %v", query)
	}
}

func TestUpTimeListPageAndChecksN(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	var listQuery, checksQuery url.Values
	routes["GET /api/v1/uptime/monitors"] = func(w http.ResponseWriter, r *http.Request) {
		listQuery = r.URL.Query()
		envelopeJSON(t, []map[string]any{{"id": "1"}})(w, r)
	}
	routes["GET /api/v1/uptime/monitors/1/checks"] = func(w http.ResponseWriter, r *http.Request) {
		checksQuery = r.URL.Query()
		envelopeJSON(t, []map[string]any{{"success": true}})(w, r)
	}

	c := New("tok", WithAPIBase(srv.URL))
	if _, err := c.UpTime.ListPage(context.Background(), 5, 0); err != nil {
		t.Fatal(err)
	}
	if listQuery.Get("limit") != "5" || listQuery.Has("offset") {
		t.Errorf("got list query %v", listQuery)
	}
	if _, err := c.UpTime.ChecksN(context.Background(), "1", 200); err != nil {
		t.Fatal(err)
	}
	if checksQuery.Get("limit") != "200" {
		t.Errorf("got checks query %v", checksQuery)
	}
}

func TestEdgeDBQueryTruncated(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["POST /api/v1/edgedb/meubanco/query"] = envelopeJSON(t, map[string]any{
		"columns": []string{"id"}, "rows": [][]any{{1}}, "truncated": true,
	})

	c := New("tok", WithAPIBase(srv.URL))
	result, err := c.EdgeDB.Query(context.Background(), "meubanco", "SELECT id FROM t", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Truncated || len(result.Rows) != 1 {
		t.Errorf("got %+v", result)
	}
}

func TestNCMList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ncm"] = envelopeJSON(t, []map[string]any{{"codigo": "3305.10.00", "descricao": "- Xampus"}})

	c := New("", WithAPIBase(srv.URL))
	result, err := c.NCM.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Codigo != "3305.10.00" {
		t.Errorf("got %+v", result)
	}
}

func TestOMSList(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/oms/cid10"] = envelopeJSON(t, []map[string]any{{"codigo": "A00", "nome": "Cólera"}})

	c := New("", WithAPIBase(srv.URL))
	result, err := c.OMS.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Nome != "Cólera" {
		t.Errorf("got %+v", result)
	}
}

func TestIPSelfIP(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	routes["GET /api/v1/ip/self/ip"] = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("203.0.113.9\n"))
	}

	c := New("", WithAPIBase(srv.URL))
	ip, err := c.IP.SelfIP(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if ip != "203.0.113.9" {
		t.Errorf("got %q", ip)
	}

	routes["GET /api/v1/ip/self/ip"] = errorJSON(http.StatusTooManyRequests, "limite")
	if _, err := c.IP.SelfIP(context.Background()); !IsRateLimit(err) {
		t.Errorf("got %v, want 429", err)
	}
}

func TestDiasUteisContarFeriadosComoUteis(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	var feriados []string
	routes["GET /api/v1/diasuteis"] = func(w http.ResponseWriter, r *http.Request) {
		feriados = append(feriados, r.URL.Query().Get("feriados"))
		envelopeJSON(t, map[string]any{"dias_uteis": []string{}, "total": 0})(w, r)
	}

	c := New("tok", WithAPIBase(srv.URL))
	ctx := context.Background()
	for _, opts := range []*DiasUteisOptions{nil, {ContarFeriadosComoUteis: true}, {ExcluirFeriados: true}} {
		if _, err := c.DiasUteis.Count(ctx, "2026-01-01", "2026-01-31", opts); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(feriados, ",") != ",false,false" {
		t.Errorf("got feriados params %q", feriados)
	}
}

func TestDiasUteisContarFacultativosComoUteis(t *testing.T) {
	srv, routes, _ := newTestServer(t)
	var got []string
	routes["GET /api/v1/diasuteis"] = func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Query().Get("facultativos"))
		envelopeJSON(t, map[string]any{"dias_uteis": []string{}, "total": 0})(w, r)
	}

	c := New("tok", WithAPIBase(srv.URL))
	ctx := context.Background()
	for _, opts := range []*DiasUteisOptions{nil, {ContarFacultativosComoUteis: true}} {
		if _, err := c.DiasUteis.Count(ctx, "2026-02-16", "2026-02-20", opts); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(got, ",") != ",false" {
		t.Errorf("got facultativos params %q", got)
	}
}
