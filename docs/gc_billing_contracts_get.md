## gc billing contracts get

Get billing contract

### Synopsis

Get billing contract

```
gc billing contracts get [contractId] [flags]
```

### Options

```
  -h, --help                             help for get
      --includeAiSubItemCharges string   Whether to include contract plans representing AI sub-item charges. When false, excludes plans for AI token bundle SKUs whose product.unitOfMeasure is not Token. When true or omitted, returns all contract plans. Valid values: true, false
```

### Options inherited from parent commands

```
      --accesstoken string    accessToken override
      --clientid string       clientId override
      --clientsecret string   clientSecret override
      --environment string    environment override. E.g. mypurecloud.com.au or ap-southeast-2
  -i, --indicateprogress      Trace progress indicators to stderr
      --inputformat string    Data input format. Supported formats: YAML, JSON
      --outputformat string   Data output format. Supported formats: YAML, JSON
  -p, --profile string        Name of the profile to use for configuring the cli (default "DEFAULT")
      --transform string      Provide a Go template file for transforming output data
      --transformstr string   Provide a Go template string for transforming output data
```

### SEE ALSO

* [gc billing contracts](gc_billing_contracts.html)	 - /api/v2/billing/contracts


