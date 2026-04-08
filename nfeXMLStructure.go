package main

import "encoding/xml"

type NFeProc struct {
	XMLName xml.Name `xml:"nfeProc"`
	NFe     NFe      `xml:"NFe"`
	ProtNFe ProtNFe  `xml:"protNFe"`
}

type NFe struct {
	InfNFe InfNFe `xml:"infNFe"`
}

type ProtNFe struct {
	InfProt InfProt `xml:"infProt"`
}

type InfProt struct {
	NProt string `xml:"nProt"`

	DhRecbto string `xml:"dhRecbto"`
}

type InfNFe struct {
	Ide  Ide   `xml:"ide"`
	Emit Emit  `xml:"emit"`
	Dest Dest  `xml:"dest"`
	Det  []Det `xml:"det"`

	Total   Total   `xml:"total"`
	Transp  Transp  `xml:"transp"`
	Cobr    Cobr    `xml:"cobr"`
	InfAdic InfAdic `xml:"infAdic"`
}

type Ide struct {
	NNF   string `xml:"nNF"`
	Serie string `xml:"serie"`

	DhEmi    string `xml:"dhEmi"`
	DhSaiEnt string `xml:"dhSaiEnt"`
	NatOp    string `xml:"natOp"`
	TpNF     string `xml:"tpNF"`
	TpAmb    string `xml:"tpAmb"`
}

type Emit struct {
	CNPJ string `xml:"CNPJ"`

	XNome     string    `xml:"xNome"`
	XFant     string    `xml:"xFant"`
	IE        string    `xml:"IE"`
	IEST      string    `xml:"IEST"`
	EnderEmit EnderEmit `xml:"enderEmit"`
}

type EnderEmit struct {
	XLgr    string `xml:"xLgr"`
	Nro     string `xml:"nro"`
	XCpl    string `xml:"xCpl"`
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
	XCpl    string `xml:"xCpl"`
	XBairro string `xml:"xBairro"`
	XMun    string `xml:"xMun"`
	UF      string `xml:"UF"`

	CEP  string `xml:"CEP"`
	Fone string `xml:"fone"`
}

type Det struct {
	NItem   string  `xml:"nItem,attr"`
	Prod    Prod    `xml:"prod"`
	Imposto Imposto `xml:"imposto"`
}

type Prod struct {
	CProd  string `xml:"cProd"`
	XProd  string `xml:"xProd"`
	NCM    string `xml:"NCM"`
	CFOP   string `xml:"CFOP"`
	UCom   string `xml:"uCom"`
	QCom   string `xml:"qCom"`
	VUnCom string `xml:"vUnCom"`
	VProd  string `xml:"vProd"`
}

type Imposto struct {
	ICMS ICMS `xml:"ICMS"`
	IPI  IPI  `xml:"IPI"`
}

type ICMS struct {
	Inner []ICMSInner `xml:",any"`
}

type ICMSInner struct {
	XMLName xml.Name
	CST     string `xml:"CST"`
	CSOSN   string `xml:"CSOSN"`
	VBC     string `xml:"vBC"`
	PICMS   string `xml:"pICMS"`
	VICMS   string `xml:"vICMS"`
}

type IPI struct {
	Inner []IPIInner `xml:",any"`
}

type IPIInner struct {
	XMLName xml.Name
	CST     string `xml:"CST"`
	VBC     string `xml:"vBC"`
	PIPI    string `xml:"pIPI"`
	VIPI    string `xml:"vIPI"`
}

type Total struct {
	ICMSTot ICMSTot `xml:"ICMSTot"`
}

type ICMSTot struct {
	VBC      string `xml:"vBC"`
	VICMS    string `xml:"vICMS"`
	VBCST    string `xml:"vBCST"`
	VST      string `xml:"vST"`
	VTotTrib string `xml:"vTotTrib"`
	VProd    string `xml:"vProd"`
	VFrete   string `xml:"vFrete"`
	VSeg     string `xml:"vSeg"`
	VDesc    string `xml:"vDesc"`
	VOutro   string `xml:"vOutro"`
	VIPI     string `xml:"vIPI"`
	VNF      string `xml:"vNF"`
}

type Transp struct {
	ModFrete   string     `xml:"modFrete"`
	Transporta Transporta `xml:"transporta"`
	VeicTransp VeicTransp `xml:"veicTransp"`
	Vol        Vol        `xml:"vol"`
}

type Transporta struct {
	CNPJ   string `xml:"CNPJ"`
	CPF    string `xml:"CPF"`
	XNome  string `xml:"xNome"`
	IE     string `xml:"IE"`
	XEnder string `xml:"xEnder"`
	XMun   string `xml:"xMun"`
	UF     string `xml:"UF"`
}

type VeicTransp struct {
	Placa string `xml:"placa"`
	UF    string `xml:"UF"`

	RNTC string `xml:"RNTC"`
}

type Vol struct {
	QVol  string `xml:"qVol"`
	Esp   string `xml:"esp"`
	Marca string `xml:"marca"`
	NVol  string `xml:"nVol"`
	PesoL string `xml:"pesoL"`
	PesoB string `xml:"pesoB"`
}

type Cobr struct {
	Fat Fat   `xml:"fat"`
	Dup []Dup `xml:"dup"`
}

type Fat struct {
	NFat  string `xml:"nFat"`
	VOrig string `xml:"vOrig"`
	VDesc string `xml:"vDesc"`
	VLiq  string `xml:"vLiq"`
}

type Dup struct {
	NDup  string `xml:"nDup"`
	DVenc string `xml:"dVenc"`
	VDup  string `xml:"vDup"`
}

type InfAdic struct {
	InfCpl   string `xml:"infCpl"`
	InfFisco string `xml:"infAdFisco"`
}

// ─── View model ───────────────────────────────────────────────────────────────

type DanfeData struct {
	InfNFe
	ChaveAcesso string
	Protocolo   string
	DhRecbto    string
}
