package main

import "encoding/xml"

type NFeProc struct {
	XMLName xml.Name `xml:"nfeProc"`
	NFe     NFe      `xml:"NFe"`
}

type NFe struct {
	InfNFe InfNFe `xml:"infNFe"`
}

type InfNFe struct {
	Ide  Ide   `xml:"ide"`
	Emit Emit  `xml:"emit"`
	Dest Dest  `xml:"dest"`
	Det  []Det `xml:"det"`

	Total  Total  `xml:"total"`
	Transp Transp `xml:"transp"`
	Cobr   Cobr   `xml:"cobr"`
}

type Ide struct {
	NNF   string `xml:"nNF"`
	Serie string `xml:"serie"`
	DhEmi string `xml:"dhEmi"`
	NatOp string `xml:"natOp"`
	TpNF  string `xml:"tpNF"`
	TpAmb string `xml:"tpAmb"`
}

type Emit struct {
	CNPJ  string `xml:"CNPJ"`
	XNome string `xml:"xNome"`
	XFant string `xml:"xFant"`
	IE    string `xml:"IE"`

	EnderEmit EnderEmit `xml:"enderEmit"`
}

type EnderEmit struct {
	XLgr    string `xml:"xLgr"`
	Nro     string `xml:"nro"`
	XBairro string `xml:"xBairro"`
	XMun    string `xml:"xMun"`
	UF      string `xml:"UF"`
	CEP     string `xml:"CEP"`
	Fone    string `xml:"fone"`
}

type Dest struct {
	CNPJ      string    `xml:"CNPJ"`
	CPF       string    `xml:"CPF"`
	XNome     string    `xml:"xNome"`
	IE        string    `xml:"IE"`
	Email     string    `xml:"email"`
	EnderDest EnderDest `xml:"enderDest"`
}

type EnderDest struct {
	XLgr    string `xml:"xLgr"`
	Nro     string `xml:"nro"`
	XBairro string `xml:"xBairro"`
	XMun    string `xml:"xMun"`
	UF      string `xml:"UF"`
	CEP     string `xml:"CEP"`
}

type Det struct {
	NItem string `xml:"nItem,attr"`
	Prod  Prod   `xml:"prod"`
}

type Prod struct {
	XProd  string `xml:"xProd"`
	NCM    string `xml:"NCM"`
	CFOP   string `xml:"CFOP"`
	UCom   string `xml:"uCom"`
	QCom   string `xml:"qCom"`
	VUnCom string `xml:"vUnCom"`
	VProd  string `xml:"vProd"`
}

type Total struct {
	ICMSTot ICMSTot `xml:"ICMSTot"`
}

type ICMSTot struct {
	VBC     string `xml:"vBC"`
	VICMS   string `xml:"vICMS"`
	VProd   string `xml:"vProd"`
	VFrete  string `xml:"vFrete"`
	VSeg    string `xml:"vSeg"`
	VDesc   string `xml:"vDesc"`
	VPIS    string `xml:"vPIS"`
	VCOFINS string `xml:"vCOFINS"`
	VNF     string `xml:"vNF"`
}

type Transp struct {
	ModFrete string `xml:"modFrete"`
}

type Cobr struct {
	Dup []Dup `xml:"dup"`
}

type Dup struct {
	NDup  string `xml:"nDup"`
	DVenc string `xml:"dVenc"`
	VDup  string `xml:"vDup"`
}
