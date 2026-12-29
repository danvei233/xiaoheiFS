package domain

import "time"

type Region struct {
	ID          int64
	GoodsTypeID int64
	Code        string
	Name        string
	Active      bool
}

type GoodsType struct {
	ID                     int64
	Code                   string
	Name                   string
	Active                 bool
	SortOrder              int
	AutomationCategory     string
	AutomationPluginID     string
	AutomationInstanceID   string
	AutomationConfigCipher string `json:"-"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type PlanGroup struct {
	UpstreamPaused    bool
	ID                int64
	GoodsTypeID       int64
	RegionID          int64
	Name              string
	LineID            int64
	UnitCore          int64
	UnitMem           int64
	UnitDisk          int64
	UnitBW            int64
	AddCoreMin        int
	AddCoreMax        int
	AddCoreStep       int
	AddMemMin         int
	AddMemMax         int
	AddMemStep        int
	AddDiskMin        int
	AddDiskMax        int
	AddDiskStep       int
	AddBWMin          int
	AddBWMax          int
	AddBWStep         int
	Active            bool
	Visible           bool
	CapacityRemaining int
	SortOrder         int
}

// PackageQuotas records the limits advertised at import. Missing and zero differ.
type PackageQuotas struct {
	PortSpecified bool   `json:"port_specified,omitempty"`
	Snapshot      *int32 `json:"snapshot_num,omitempty"`
	Backups       *int32 `json:"backup_num,omitempty"`
	TrafficGB     *int64 `json:"traffic,omitempty"`
	IPCount       *int32 `json:"ipnum,omitempty"`
	DomainCount   *int32 `json:"nat_domain_num,omitempty"`
	IsNAT         *int32 `json:"is_nat,omitempty"`
}

type Package struct {
	ProviderValues       string `json:"-"`
	Quotas               *PackageQuotas
	ID                   int64
	GoodsTypeID          int64
	PlanGroupID          int64
	ProductID            int64
	IntegrationPackageID int64
	PriceSync            string
	PricePercent         int
	Name                 string
	Cores                int
	MemoryGB             int
	DiskGB               int
	BandwidthMB          int
	CPUModel             string
	Monthly              int64
	PortNum              int
	SortOrder            int
	Active               bool
	Visible              bool
	CapacityRemaining    int
}

type SystemImage struct {
	ID        int64
	ImageID   int64
	Name      string
	Type      string
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type BillingCycle struct {
	ID         int64
	Name       string
	Months     int
	Multiplier float64
	MinQty     int
	MaxQty     int
	Active     bool
	SortOrder  int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
