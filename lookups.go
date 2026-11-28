package alicercelabs

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// IPService is the client's IP Intelligence API — client.IP.
// Capability-based enrichment: geo, ASN, cloud and privacy signals are
// each resolved from their own best available source, independently — a
// field with no evidence is nil, never a fabricated zero value.
type IPService struct{ c *Client }

// IPResult is one IP lookup's answer.
type IPResult struct {
	IP       string  `json:"ip"`
	Version  int     `json:"version"` // 4 or 6
	Scope    string  `json:"scope"`   // "public", "private", "loopback", "carrier_grade_nat", ...
	Routable bool    `json:"routable"`
	Hostname *string `json:"hostname"` // reverse DNS — nil unless ?include=hostname was used

	Location *IPLocation `json:"location"` // nil for non-routable scopes, or if no geo source had data
	Network  *IPNetwork  `json:"network"`
	Privacy  IPPrivacy   `json:"privacy"`
	Traits   IPTraits    `json:"traits"`

	Meta IPMeta `json:"meta"`
}

type IPContinent struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type IPCountry struct {
	Code string `json:"code"` // ISO 3166-1 alpha-2
	Name string `json:"name"`
	IsEU bool   `json:"is_eu"`
}

type IPRegion struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type IPLocation struct {
	Continent        *IPContinent `json:"continent"`
	Country          *IPCountry   `json:"country"`
	Region           *IPRegion    `json:"region"`
	City             *string      `json:"city"`
	PostalCode       *string      `json:"postal_code"`
	Latitude         *float64     `json:"latitude"`
	Longitude        *float64     `json:"longitude"`
	AccuracyRadiusKM *int         `json:"accuracy_radius_km"`
	GeonameID        *int         `json:"geoname_id"`
	Timezone         *string      `json:"timezone"`
}

type IPCloud struct {
	Provider string  `json:"provider"` // "aws", "gcp", "azure", "cloudflare", ...
	Service  *string `json:"service"`
	Region   *string `json:"region"`
}

type IPRPKI struct {
	Status    string  `json:"status"` // "valid", "invalid", "not_found", "unknown"
	OriginASN *int    `json:"origin_asn"`
	Prefix    *string `json:"prefix"`
}

type IPNetwork struct {
	CIDR         *string  `json:"cidr"` // the matched prefix, when a longest-prefix-match source contributed
	ASN          *int     `json:"asn"`  // a real number, never a composed "AS<n>" string
	ASNName      *string  `json:"asn_name"`
	ASNDomain    *string  `json:"asn_domain"`
	Organization *string  `json:"organization"`
	ISP          *string  `json:"isp"`
	RIR          *string  `json:"rir"`
	Type         string   `json:"type"` // "isp", "hosting", "business", "cdn", "mobile", ...
	Cloud        *IPCloud `json:"cloud"`
	RPKI         *IPRPKI  `json:"rpki"`
}

type IPVPN struct {
	Detected   bool    `json:"detected"`
	Provider   *string `json:"provider"`
	Confidence string  `json:"confidence"` // "high", "medium", "low", "unknown"
	LastSeen   *string `json:"last_seen"`
}

type IPProxy struct {
	Detected   bool    `json:"detected"`
	Type       *string `json:"type"`
	Confidence string  `json:"confidence"`
	LastSeen   *string `json:"last_seen"`
}

type IPTor struct {
	Detected bool  `json:"detected"`
	ExitNode *bool `json:"exit_node"`
}

type IPRelay struct {
	Detected bool    `json:"detected"`
	Provider *string `json:"provider"`
}

type IPResidentialProxy struct {
	Detected   bool    `json:"detected"`
	Provider   *string `json:"provider"`
	Confidence string  `json:"confidence"`
}

// IPPrivacy holds anonymization signals — Detected is always known (never
// a pointer): "checked, not detected" is itself informative.
type IPPrivacy struct {
	Anonymous        *bool              `json:"anonymous"`
	VPN              IPVPN              `json:"vpn"`
	Proxy            IPProxy            `json:"proxy"`
	Tor              IPTor              `json:"tor"`
	Relay            IPRelay            `json:"relay"`
	ResidentialProxy IPResidentialProxy `json:"residential_proxy"`
}

type IPTraits struct {
	Hosting    *bool `json:"hosting"`
	Datacenter *bool `json:"datacenter"`
	Mobile     *bool `json:"mobile"`
	Satellite  *bool `json:"satellite"`
	Crawler    *bool `json:"crawler"`
	Bogon      bool  `json:"bogon"` // true for non-public scopes — always known, never nil
}

type IPConfidence struct {
	Country string `json:"country"`
	Region  string `json:"region"`
	City    string `json:"city"`
	Network string `json:"network"`
	Privacy string `json:"privacy"`
}

type IPMeta struct {
	UpdatedAt  string              `json:"updated_at"`
	Confidence IPConfidence        `json:"confidence"`
	Sources    map[string][]string `json:"sources,omitempty"` // only with IncludeSourceDetails
}

// IPLookupOptions are optional query parameters shared by Lookup, Self and
// Batch. A nil *IPLookupOptions is equivalent to the zero value.
type IPLookupOptions struct {
	// Fields, when non-empty, restricts the response to these dot-notation
	// paths (e.g. "location.country", "network.asn") — "ip" is always kept.
	Fields []string
	// IncludeSourceDetails adds Meta.Sources (which provider/dataset
	// answered each category) to the response.
	IncludeSourceDetails bool
	// Lang selects the language for geographic names only (continent,
	// country, region, city) — e.g. "pt-BR". Empty uses the API default (en).
	Lang string
}

func (o *IPLookupOptions) query() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if len(o.Fields) > 0 {
		q.Set("fields", strings.Join(o.Fields, ","))
	}
	if o.IncludeSourceDetails {
		q.Set("include", "source_details")
	}
	if o.Lang != "" {
		q.Set("lang", o.Lang)
	}
	return q
}

// Lookup resolves a specific public IPv4/IPv6 address. A private/reserved
// address is not an error — it comes back as a partial profile (Scope/
// Routable set, the rest nil). opts may be nil.
func (s *IPService) Lookup(ctx context.Context, ip string, opts *IPLookupOptions) (*IPResult, error) {
	var out IPResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ip/"+pathSeg(ip), opts.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Self resolves the caller — the IP the request itself came from. opts
// may be nil.
func (s *IPService) Self(ctx context.Context, opts *IPLookupOptions) (*IPResult, error) {
	var out IPResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ip/self", opts.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SelfIP returns just the caller's address as text (IPv4 or IPv6,
// whichever the connection used), from GET /ip/self/ip. Same quota as
// Self, without the profile.
func (s *IPService) SelfIP(ctx context.Context) (string, error) {
	resp, err := s.c.doRaw(ctx, "GET", s.c.APIBase, "/api/v1/ip/self/ip", nil, nil, nil)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(resp.Content)), nil
}

// IPBatchItem is one entry of Batch's answer — Data is set on success,
// Error otherwise (never both).
type IPBatchItem struct {
	IP      string        `json:"ip"`
	Success bool          `json:"success"`
	Data    *IPResult     `json:"data,omitempty"`
	Error   *IPBatchError `json:"error,omitempty"`
}

type IPBatchError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Batch resolves up to 100 IPs in one call. Each address is resolved
// independently — one malformed entry never fails the whole batch, it
// just gets Success:false in its own slot. opts may be nil.
func (s *IPService) Batch(ctx context.Context, ips []string, opts *IPLookupOptions) ([]IPBatchItem, error) {
	body, err := jsonBody(map[string]any{"ips": ips})
	if err != nil {
		return nil, err
	}
	var out struct {
		Results []IPBatchItem `json:"results"`
	}
	if err := s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/ip/batch", opts.query(), body, &out); err != nil {
		return nil, err
	}
	return out.Results, nil
}

// CEPService is the client's CEP (Brazilian postal code) API — client.CEP.
type CEPService struct{ c *Client }

// CEPResult is one address lookup's answer. Municipio (not "cidade") is
// the field name the API itself uses.
type CEPResult struct {
	CEP              string `json:"cep"`
	Logradouro       string `json:"logradouro"`
	Complemento      string `json:"complemento,omitempty"`
	Bairro           string `json:"bairro"`
	Municipio        string `json:"municipio"`
	MunicipioCodIBGE int64  `json:"municipio_cod_ibge,omitempty"`
	UF               string `json:"uf"`
	Nome             string `json:"nome,omitempty"`
	DDD              string `json:"ddd,omitempty"`
}

// CEPGetOptions are Get's optional query parameters.
type CEPGetOptions struct {
	// DDD enriches the response with the city's phone area code.
	DDD bool
}

// Get looks up an address by CEP. opts may be nil.
func (s *CEPService) Get(ctx context.Context, cep string, opts *CEPGetOptions) (*CEPResult, error) {
	q := url.Values{}
	if opts != nil && opts.DDD {
		q.Set("ddd", "true")
	}
	var out CEPResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cep/"+pathSeg(cep), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Search is a reverse lookup: street name -> CEPs, when you don't have the
// code yet.
func (s *CEPService) Search(ctx context.Context, uf, cidade, logradouro string) ([]CEPResult, error) {
	q := url.Values{"uf": {uf}, "cidade": {cidade}, "logradouro": {logradouro}}
	var out []CEPResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cep/busca", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Cities lists every city AlicerceLabs has CEP data for in a given state.
func (s *CEPService) Cities(ctx context.Context, uf string) ([]string, error) {
	q := url.Values{"uf": {uf}}
	var out []string
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cep/cidades", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Neighborhoods lists every neighborhood in a given city.
func (s *CEPService) Neighborhoods(ctx context.Context, uf, cidade string) ([]string, error) {
	q := url.Values{"uf": {uf}, "cidade": {cidade}}
	var out []string
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cep/bairros", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CEPDistance is Distance's answer.
type CEPDistance struct {
	DistanceKM  float64 `json:"distance_km"`
	DurationMin float64 `json:"duration_min,omitempty"`
}

// Distance returns the straight-line distance between two CEPs — or, with
// rota=true, driving distance/duration too.
func (s *CEPService) Distance(ctx context.Context, origem, destino string, rota bool) (*CEPDistance, error) {
	q := url.Values{}
	if rota {
		q.Set("rota", "true")
	}
	var out CEPDistance
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cep/distance/"+pathSeg(origem)+"/"+pathSeg(destino), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CNPJService is the client's CNPJ (Brazilian company registry) API —
// client.CNPJ. Field names match the API's own (Portuguese, same layout
// the Federal Revenue itself uses), not a translated set.
type CNPJService struct{ c *Client }

type CNPJCNAE struct {
	Codigo    int    `json:"codigo"`
	Descricao string `json:"descricao"`
}

type CNPJEndereco struct {
	Logradouro      string `json:"logradouro,omitempty"`
	Numero          string `json:"numero,omitempty"`
	Complemento     string `json:"complemento,omitempty"`
	Bairro          string `json:"bairro,omitempty"`
	CEP             string `json:"cep,omitempty"`
	Municipio       string `json:"municipio,omitempty"`
	CodigoMunicipio int    `json:"codigo_municipio_ibge,omitempty"`
	UF              string `json:"uf,omitempty"`
}

// CNPJSocio is one entry in the QSA (quadro de sócios e administradores)
// — CPFCNPJMascarado already comes masked from the API (***XXXXXX**),
// never plaintext.
type CNPJSocio struct {
	Nome             string `json:"nome"`
	Qualificacao     string `json:"qualificacao"`
	DataEntrada      string `json:"data_entrada,omitempty"`
	CPFCNPJMascarado string `json:"cpf_cnpj_mascarado,omitempty"`
	FaixaEtaria      string `json:"faixa_etaria,omitempty"`
}

// CNPJResult is one company lookup's answer. Meta.Fonte says which
// source answered ("local" or "brasilapi") — see the CNPJ API's docs for
// why there are two.
type CNPJResult struct {
	CNPJ   string `json:"cnpj"`
	Matriz bool   `json:"matriz"`

	RazaoSocial  string `json:"razao_social"`
	NomeFantasia string `json:"nome_fantasia,omitempty"`

	SituacaoCadastral          int    `json:"situacao_cadastral"`
	DescricaoSituacaoCadastral string `json:"descricao_situacao_cadastral"`
	DataSituacaoCadastral      string `json:"data_situacao_cadastral,omitempty"`
	MotivoSituacaoCadastral    int    `json:"motivo_situacao_cadastral,omitempty"`
	DescricaoMotivoSituacao    string `json:"descricao_motivo_situacao_cadastral,omitempty"`

	DataInicioAtividade string `json:"data_inicio_atividade,omitempty"`

	NaturezaJuridica       string `json:"natureza_juridica,omitempty"`
	CodigoNaturezaJuridica int    `json:"codigo_natureza_juridica,omitempty"`

	Porte         string  `json:"porte,omitempty"`
	CapitalSocial float64 `json:"capital_social"`

	CNAEFiscal      CNPJCNAE   `json:"cnae_fiscal"`
	CNAESecundarios []CNPJCNAE `json:"cnaes_secundarios,omitempty"`

	Endereco CNPJEndereco `json:"endereco"`

	Telefone string `json:"telefone,omitempty"`
	Email    string `json:"email,omitempty"`

	OpcaoPeloSimples *bool `json:"opcao_pelo_simples"`
	OpcaoPeloMEI     *bool `json:"opcao_pelo_mei"`

	QSA []CNPJSocio `json:"qsa,omitempty"`

	Meta struct {
		Fonte string `json:"fonte"`
	} `json:"meta"`
}

// Get looks up a company by CNPJ, with or without punctuation
// ("33683111000280" or "33.683.111/0002-80"). Alphanumeric CNPJs (IN RFB
// 2.229/2024, e.g. "12.ABC.345/01DE-35") work the same way, in either
// case. Punctuation is stripped before the call, since the "/" in a
// formatted CNPJ can't travel inside a URL path segment; letters are left
// for the API to validate.
func (s *CNPJService) Get(ctx context.Context, cnpj string) (*CNPJResult, error) {
	var out CNPJResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cnpj/"+pathSeg(stripCNPJPunctuation(cnpj)), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// stripCNPJPunctuation drops ".", "/", "-" and spaces, and nothing else.
func stripCNPJPunctuation(cnpj string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '.', '/', '-', ' ':
			return -1
		}
		return r
	}, cnpj)
}

// CPFService is the client's CPF API — client.CPF. Check-digit
// validation and issuing fiscal region only, no external source
// involved (see the API's own docs).
type CPFService struct{ c *Client }

// CPFResult is Get's answer.
type CPFResult struct {
	CPF          string   `json:"cpf"`
	Valido       bool     `json:"valido"`
	RegiaoFiscal int      `json:"regiao_fiscal"`
	Estados      []string `json:"estados"`
}

// Get validates a CPF (with or without punctuation) and resolves its
// issuing fiscal region.
func (s *CPFService) Get(ctx context.Context, cpf string) (*CPFResult, error) {
	var out CPFResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cpf/"+pathSeg(cpf), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FeriadosService is the client's national holidays API —
// client.Feriados.
type FeriadosService struct{ c *Client }

// Holiday is one entry of List's answer.
type Holiday struct {
	Data string `json:"data"` // YYYY-MM-DD
	Nome string `json:"nome"`
	Tipo string `json:"tipo"` // "fixo" or "movel"
	// Categoria is "feriado" (holiday by law), "ponto_facultativo"
	// (Carnaval and Corpus Christi, optional at federal level) or
	// "data_comemorativa" (Easter, always a Sunday).
	Categoria string `json:"categoria"`
}

// List returns Brazil's national holidays (fixed and moveable) for a
// given year, 1900 through 2199. Each holiday only shows up from the year
// its law took effect (Consciência Negra from 2024, Nossa Senhora
// Aparecida from 1980).
func (s *FeriadosService) List(ctx context.Context, ano int) ([]Holiday, error) {
	var out []Holiday
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/feriados/"+strconv.Itoa(ano), nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DiasUteisService is the client's business-day API — client.DiasUteis.
// Derives from Feriados internally, server-side.
type DiasUteisService struct{ c *Client }

// DiasUteisResult is Count's answer.
type DiasUteisResult struct {
	DiasUteis []string `json:"dias_uteis"`
	Total     int      `json:"total"`
}

// DiasUteisOptions configures Count. The zero value counts national
// holidays as non-business days (the API's own default).
type DiasUteisOptions struct {
	// ContarFeriadosComoUteis, when true, counts only weekends as
	// non-business days: national holidays count as business days
	// (feriados=false in the API).
	ContarFeriadosComoUteis bool
	// Deprecated: the name says the opposite of what it does. Use
	// ContarFeriadosComoUteis, which behaves exactly the same.
	ExcluirFeriados bool
	// ContarFacultativosComoUteis, when true, counts Carnaval and Corpus
	// Christi (federal ponto facultativo, not holidays by law) as business
	// days (facultativos=false in the API).
	ContarFacultativosComoUteis bool
}

// Count returns every business day between dataInicial and dataFinal
// (both YYYY-MM-DD, inclusive), skipping weekends and, unless opts says
// otherwise, national holidays. Range capped at 10 years by the API.
func (s *DiasUteisService) Count(ctx context.Context, dataInicial, dataFinal string, opts *DiasUteisOptions) (*DiasUteisResult, error) {
	q := url.Values{"data_inicial": {dataInicial}, "data_final": {dataFinal}}
	if opts != nil && (opts.ContarFeriadosComoUteis || opts.ExcluirFeriados) {
		q.Set("feriados", "false")
	}
	if opts != nil && opts.ContarFacultativosComoUteis {
		q.Set("facultativos", "false")
	}
	var out DiasUteisResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/diasuteis", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ISBNService is the client's ISBN API — client.ISBN.
type ISBNService struct{ c *Client }

// ISBNResult is Get's answer. Meta.Fonte says which source answered
// ("open-library" or "brasilapi").
type ISBNResult struct {
	ISBN      string   `json:"isbn"`
	Titulo    string   `json:"titulo"`
	Subtitulo string   `json:"subtitulo,omitempty"`
	Autores   []string `json:"autores,omitempty"`
	Editora   string   `json:"editora,omitempty"`
	AnoPub    string   `json:"ano_publicacao,omitempty"`
	Paginas   int      `json:"paginas,omitempty"`
	CapaURL   string   `json:"capa_url,omitempty"`
	Meta      struct {
		Fonte string `json:"fonte"`
	} `json:"meta"`
}

// Get looks up a book's metadata by ISBN-10 or ISBN-13, with or without
// hyphens.
func (s *ISBNService) Get(ctx context.Context, isbn string) (*ISBNResult, error) {
	var out ISBNResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/isbn/"+pathSeg(isbn), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// IBGEService is the client's IBGE API — client.IBGE. Regions, states,
// municipalities and CNAE (business activity) classes, no fallback (the
// source is already the official one).
type IBGEService struct{ c *Client }

type IBGERegiao struct {
	ID    int    `json:"id"`
	Sigla string `json:"sigla"`
	Nome  string `json:"nome"`
}

type IBGEEstado struct {
	ID     int        `json:"id"`
	Sigla  string     `json:"sigla"`
	Nome   string     `json:"nome"`
	Regiao IBGERegiao `json:"regiao"`
}

type IBGEMunicipio struct {
	CodigoIBGE int    `json:"codigo_ibge"`
	Nome       string `json:"nome"`
	UF         string `json:"uf"`
}

type IBGECNAECategoria struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

type IBGECNAEClasse struct {
	Codigo    string            `json:"codigo"`
	Descricao string            `json:"descricao"`
	Grupo     IBGECNAECategoria `json:"grupo"`
	Divisao   IBGECNAECategoria `json:"divisao"`
	Secao     IBGECNAECategoria `json:"secao"`
}

// Regioes lists Brazil's 5 macro-regions.
func (s *IBGEService) Regioes(ctx context.Context) ([]IBGERegiao, error) {
	var out []IBGERegiao
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ibge/regioes", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Estados lists every Brazilian state.
func (s *IBGEService) Estados(ctx context.Context) ([]IBGEEstado, error) {
	var out []IBGEEstado
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ibge/uf", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Estado looks up one state by sigla ("SP") or IBGE code ("35").
func (s *IBGEService) Estado(ctx context.Context, codigo string) (*IBGEEstado, error) {
	var out IBGEEstado
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ibge/uf/"+pathSeg(codigo), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Municipios lists every municipality of a state (sigla, e.g. "SP").
func (s *IBGEService) Municipios(ctx context.Context, uf string) ([]IBGEMunicipio, error) {
	var out []IBGEMunicipio
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ibge/municipios/"+pathSeg(uf), nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CNAEClasses lists every CNAE (business activity) class.
func (s *IBGEService) CNAEClasses(ctx context.Context) ([]IBGECNAEClasse, error) {
	var out []IBGECNAEClasse
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ibge/cnae", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CNAE looks up one CNAE class by code (e.g. "01113").
func (s *IBGEService) CNAE(ctx context.Context, codigo string) (*IBGECNAEClasse, error) {
	var out IBGECNAEClasse
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ibge/cnae/"+pathSeg(codigo), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BancosService is the client's Bancos API — client.Bancos. No
// fallback: the source is already the Central Bank's own.
type BancosService struct{ c *Client }

// BancoResult is Get's answer.
type BancoResult struct {
	ISPB           string `json:"ispb"`
	Codigo         string `json:"codigo,omitempty"`
	Nome           string `json:"nome"`
	NomeExtenso    string `json:"nome_extenso,omitempty"`
	ParticipaCompe bool   `json:"participa_compe"`
	InicioOperacao string `json:"inicio_operacao,omitempty"`
}

// Get looks up a bank by its numeric code (no leading zeros, e.g. "1"
// for Banco do Brasil).
func (s *BancosService) Get(ctx context.Context, codigo string) (*BancoResult, error) {
	var out BancoResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/bancos/"+pathSeg(codigo), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns every STR participant.
func (s *BancosService) List(ctx context.Context) ([]BancoResult, error) {
	var out []BancoResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/bancos", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// NCMService is the client's NCM API — client.NCM. No fallback: the
// source is already the Siscomex's own.
type NCMService struct{ c *Client }

// NCMResult is Get's answer.
type NCMResult struct {
	Codigo     string `json:"codigo"`
	Descricao  string `json:"descricao"`
	DataInicio string `json:"data_inicio,omitempty"`
	DataFim    string `json:"data_fim,omitempty"`
	TipoAto    string `json:"tipo_ato,omitempty"`
	NumeroAto  string `json:"numero_ato,omitempty"`
	AnoAto     string `json:"ano_ato,omitempty"`
}

// Get looks up an NCM code, with or without punctuation.
func (s *NCMService) Get(ctx context.Context, codigo string) (*NCMResult, error) {
	var out NCMResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ncm/"+pathSeg(codigo), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the whole NCM table (about 10 thousand codes) in one
// response, ordered by code. Fetch it once and cache it if you're building
// an autocomplete.
func (s *NCMService) List(ctx context.Context) ([]NCMResult, error) {
	var out []NCMResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ncm", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// OMSService is the client's OMS (ICD-10) API — client.OMS. No
// fallback: the source is already DATASUS's own.
type OMSService struct{ c *Client }

// CID10Result is CID10's answer.
type CID10Result struct {
	Codigo string `json:"codigo"`
	Nome   string `json:"nome"`
}

// CID10 looks up an ICD-10 code — a 3-character category ("A00") or a
// subcategory with or without a dot ("A000" or "A00.0").
func (s *OMSService) CID10(ctx context.Context, codigo string) (*CID10Result, error) {
	var out CID10Result
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/oms/cid10/"+pathSeg(codigo), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns every ICD-10 code (about 11.5 thousand, categories and
// subcategories) in one response.
func (s *OMSService) List(ctx context.Context) ([]CID10Result, error) {
	var out []CID10Result
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/oms/cid10", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CambioService is the client's Câmbio API — client.Cambio.
type CambioService struct{ c *Client }

// Cotacao is one bulletin (opening, intermediate, or PTAX close) of a day.
type Cotacao struct {
	ParidadeCompra  float64 `json:"paridade_compra"`
	ParidadeVenda   float64 `json:"paridade_venda"`
	CotacaoCompra   float64 `json:"cotacao_compra"`
	CotacaoVenda    float64 `json:"cotacao_venda"`
	DataHoraCotacao string  `json:"data_hora_cotacao"`
	TipoBoletim     string  `json:"tipo_boletim"`
}

// CambioResult is Get's answer. Meta.Fonte says which source answered
// ("bcb" or "brasilapi"). Data may differ from the requested date if it
// fell on a weekend or holiday — the search walks back to the last
// business day.
type CambioResult struct {
	Moeda    string    `json:"moeda"`
	Data     string    `json:"data"`
	Cotacoes []Cotacao `json:"cotacoes"`
	Meta     struct {
		Fonte string `json:"fonte"`
	} `json:"meta"`
}

// Get looks up a currency's PTAX rate on a date (YYYY-MM-DD).
func (s *CambioService) Get(ctx context.Context, moeda, data string) (*CambioResult, error) {
	var out CambioResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cambio/"+pathSeg(moeda)+"/"+pathSeg(data), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MoedaResult is one entry of Moedas's answer.
type MoedaResult struct {
	Simbolo   string `json:"simbolo"`
	Nome      string `json:"nome"`
	TipoMoeda string `json:"tipo_moeda"`
}

// Moedas lists every currency available for Get.
func (s *CambioService) Moedas(ctx context.Context) ([]MoedaResult, error) {
	var out []MoedaResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/cambio/moedas", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// TaxasService is the client's Taxas API — client.Taxas. Covers both
// BrasilAPI's "taxas" and "índices" categories (same source, different
// series of the same mechanism).
type TaxasService struct{ c *Client }

// TaxaResult is Get's answer.
type TaxaResult struct {
	Nome  string  `json:"nome"`
	Valor float64 `json:"valor"`
	Data  string  `json:"data"`
}

// SerieItem is one point of Serie's answer.
type SerieItem struct {
	Data  string  `json:"data"`
	Valor float64 `json:"valor"`
}

// Get returns an indicator's latest value ("selic", "cdi", "ipca" or "igpm").
func (s *TaxasService) Get(ctx context.Context, nome string) (*TaxaResult, error) {
	var out TaxaResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/taxas/"+pathSeg(nome), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the latest value of every known indicator.
func (s *TaxasService) List(ctx context.Context) ([]TaxaResult, error) {
	var out []TaxaResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/taxas", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Serie returns an indicator's historical series between dataInicial and
// dataFinal (both YYYY-MM-DD, inclusive).
func (s *TaxasService) Serie(ctx context.Context, nome, dataInicial, dataFinal string) ([]SerieItem, error) {
	q := url.Values{"inicio": {dataInicial}, "fim": {dataFinal}}
	var out []SerieItem
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/taxas/"+pathSeg(nome)+"/serie", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RegistroBRService is the client's Registro BR API — client.RegistroBR.
type RegistroBRService struct{ c *Client }

// RegistroBRResult is Get's answer. Meta.Fonte says which source
// answered ("registro.br" or "brasilapi").
type RegistroBRResult struct {
	Dominio      string   `json:"dominio"`
	Disponivel   bool     `json:"disponivel"`
	Status       []string `json:"status,omitempty"`
	RegistradoEm string   `json:"registrado_em,omitempty"`
	ExpiraEm     string   `json:"expira_em,omitempty"`
	Nameservers  []string `json:"nameservers,omitempty"`
	// Motivos explains why a domain that isn't registered still can't be
	// registered ("Categoria inválida", "Domínio já registrado sob
	// sintaxe similar").
	Motivos []string `json:"motivos,omitempty"`
	Meta    struct {
		Fonte string `json:"fonte"`
	} `json:"meta"`
}

// Get evaluates whether a .br domain is available or already registered.
// Only .br domains are accepted: anything else is a 400 from the API.
func (s *RegistroBRService) Get(ctx context.Context, dominio string) (*RegistroBRResult, error) {
	var out RegistroBRResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/registrobr/"+pathSeg(dominio), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PIXService is the client's PIX API — client.PIX. No official
// structured source exists yet (the Central Bank only publishes this
// list as a PDF) — this proxies BrasilAPI directly, no fallback chain.
type PIXService struct{ c *Client }

// ParticipanteResult is one entry of Participantes's answer.
type ParticipanteResult struct {
	ISPB                   string `json:"ispb"`
	Nome                   string `json:"nome"`
	NomeReduzido           string `json:"nome_reduzido"`
	ModalidadeParticipacao string `json:"modalidade_participacao"`
	TipoParticipacao       string `json:"tipo_participacao"`
	InicioOperacao         string `json:"inicio_operacao,omitempty"`
}

// Participantes lists every institution participating in PIX.
func (s *PIXService) Participantes(ctx context.Context) ([]ParticipanteResult, error) {
	var out []ParticipanteResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/pix/participantes", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CEPBulkResult is one entry of Bulk's answer — Endereco is set on
// success, Erro is set otherwise (never both).
type CEPBulkResult struct {
	CEP      string     `json:"cep"`
	Endereco *CEPResult `json:"endereco,omitempty"`
	Erro     string     `json:"erro,omitempty"`
}

// Bulk looks up several CEPs in one call. Costs one rate-limit unit per
// CEP requested, not one per call — see the CEP docs page.
func (s *CEPService) Bulk(ctx context.Context, ceps []string) ([]CEPBulkResult, error) {
	body, err := jsonBody(map[string]any{"ceps": ceps})
	if err != nil {
		return nil, err
	}
	var out []CEPBulkResult
	if err := s.c.doJSON(ctx, "POST", s.c.APIBase, "/api/v1/cep/lote", nil, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DNSService is the client's DNS API — client.DNS.
type DNSService struct{ c *Client }

// DNSResult is one domain's DNS lookup answer.
type DNSResult struct {
	Domain        string `json:"domain"`
	Authoritative struct {
		Servers []string `json:"servers"`
	} `json:"authoritative"`
	Security struct {
		BlockedBig  bool `json:"blocked_big"`
		BlockedNSFW bool `json:"blocked_nsfw"`
	} `json:"security"`
}

// Lookup returns A, AAAA, NS, MX, TXT and CNAME records for a domain, plus
// an ads/NSFW blocklist check.
func (s *DNSService) Lookup(ctx context.Context, domain string) (*DNSResult, error) {
	var out DNSResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/dns/"+pathSeg(domain), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EmailService is the client's email verification API — client.Email.
type EmailService struct{ c *Client }

// EmailResult is one email verification's answer.
type EmailResult struct {
	Email      string `json:"email"`
	Valid      bool   `json:"valid"`
	MXFound    bool   `json:"mx_found"`
	Disposable bool   `json:"disposable"`
}

// Verify checks an email's syntax, MX records and (if enabled
// server-side) does an SMTP probe.
func (s *EmailService) Verify(ctx context.Context, email string) (*EmailResult, error) {
	q := url.Values{"email": {email}}
	var out EmailResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/email/verify", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SSLService is the client's TLS certificate check API — client.SSL.
type SSLService struct{ c *Client }

// SSLResult is one certificate check's answer.
type SSLResult struct {
	Domain          string   `json:"domain"`
	Issuer          string   `json:"issuer"`
	Subject         string   `json:"subject"`
	NotBefore       string   `json:"not_before"`
	NotAfter        string   `json:"not_after"`
	DaysUntilExpiry int      `json:"days_until_expiry"`
	SANs            []string `json:"sans"`
	IsExpired       bool     `json:"is_expired"`
	IsSelfSigned    bool     `json:"is_self_signed"`
	IsValid         bool     `json:"is_valid"`
}

// Check returns validity, issuer and SANs for a domain's TLS certificate.
func (s *SSLService) Check(ctx context.Context, domain string) (*SSLResult, error) {
	var out SSLResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/ssl/"+pathSeg(domain), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MapsService is the client's geocoding/routing API — client.Maps.
type MapsService struct{ c *Client }

// GeocodeResult is Geocode/Reverse's answer.
type GeocodeResult struct {
	Address string  `json:"address"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

// RouteResult is Route's answer.
type RouteResult struct {
	DistanceKM  float64 `json:"distance_km"`
	DurationMin float64 `json:"duration_min"`
}

// Geocode turns an address into coordinates.
func (s *MapsService) Geocode(ctx context.Context, address string) (*GeocodeResult, error) {
	q := url.Values{"address": {address}}
	var out GeocodeResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/maps/geocode", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reverse turns coordinates into an address.
func (s *MapsService) Reverse(ctx context.Context, lat, lon float64) (*GeocodeResult, error) {
	q := url.Values{"lat": {strconv.FormatFloat(lat, 'f', -1, 64)}, "lon": {strconv.FormatFloat(lon, 'f', -1, 64)}}
	var out GeocodeResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/maps/reverse", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Route returns driving distance/duration between two "lat,lon" points.
func (s *MapsService) Route(ctx context.Context, from, to string) (*RouteResult, error) {
	q := url.Values{"from": {from}, "to": {to}}
	var out RouteResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/maps/route", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TrustService is the client's domain trust score API — client.Trust.
type TrustService struct{ c *Client }

// TrustResult is Check's answer — see https://alicercelabs.com.br/apis/trust
// for what each field in Signals means.
type TrustResult struct {
	Domain         string         `json:"domain"`
	Score          int            `json:"score"`
	Verdict        string         `json:"verdict"`
	PointsEarned   int            `json:"points_earned"`
	PointsPossible int            `json:"points_possible"`
	Signals        map[string]any `json:"signals"`
}

// Check returns a composite 0-100 trust score for a domain — SSL, DNS
// blocklist, malware history, domain age, and (for .br domains, or when
// you pass cnpj) business registration status. Pass an empty cnpj to omit
// it.
func (s *TrustService) Check(ctx context.Context, domain, cnpj string) (*TrustResult, error) {
	q := url.Values{}
	if cnpj != "" {
		q.Set("cnpj", cnpj)
	}
	var out TrustResult
	if err := s.c.doJSON(ctx, "GET", s.c.APIBase, "/api/v1/trust/"+pathSeg(domain), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
