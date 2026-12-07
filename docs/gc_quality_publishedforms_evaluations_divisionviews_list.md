## gc quality publishedforms evaluations divisionviews list

Get the published evaluation forms across any division.

### Synopsis

Get the published evaluation forms across any division.

```
gc quality publishedforms evaluations divisionviews list [flags]
```

### Options

```
  -a, --autopaginate                Automatically paginate through the results stripping page information
      --divisionId string           divisionId
      --evaluationFormType string   Return only forms of this type. Valid values: Traditional, Automated
      --filtercondition string      Filter list command output based on a given condition or regular expression
  -h, --help                        help for list
      --id strings                  A comma-delimited list of valid, published evaluation form ids - REQUIRED
      --name string                 Name
      --pageNumber string           Page number (default "1")
      --pageSize string             Page size (default "25")
  -s, --stream                      Paginate and stream data as it is being processed leaving page information intact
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

* [gc quality publishedforms evaluations divisionviews](gc_quality_publishedforms_evaluations_divisionviews.html)	 - /api/v2/quality/publishedforms/evaluations/divisionviews


