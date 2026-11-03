# Stock agent

An AI agent that will automate the analysis of the intrinsic value for shares,
using a data api to fetch share data and make deterministic calculations to 
then interact with LLM agent to provide feedback about the stock.

## Description

It's currently a command line interface application that allow to indicate the
stock to analyse and give a AI feedback.

It initial setup uses Financial Modeling Prep API to fetch the data, which is
limited to US stocks.

The calculations applies Value Investing normal methods like Discount Free
Cash Flow and Gordon's Discount Dividend Model to evaluate the dividends of
the stock.

It also has some financial health indexes to check the overall status of the 
company.

The application is a go application, following a standard structure for the
code structure, with the main function handling setup and initialisation,
and delivery the inputs for handling inside `internal` packages, will saving
models in the `pkg` folder.

### How to run

There are some environment variables required, specially for the API connection,
so a setup of `FMP_API_KEY` is needed to be available for the program to run.

For the LLM setup, by default only support Gemini as it as a free tier so
two environment variables are set up:
- `LLM_API_KEY` - the api key to use in the request
- `LLM_MODEL` - the model to use in the request, by default it will revert to "gemini-3.5-flash-lite"

Something like this will execute the program without installing:

```sh
FMP_API_KEY= LLM_API_KEY= go run cmd/main.go -ticker AAPL -margin 0.20
```

For development, in the Makefile, there are some command available, related to 
testing and coverage that are very useful. To run the unit test:

`make tests`

To run the coverage of the unit tests:

`make coverage`


## Limitations

The biggest limitation is the API to fetch data, because is limited to US stocks
and the next is the handling of cash and calculation values, while some use
`float64` and that is okay, for money value it is not great and while for 
hobby program is okay for more correct use it cause issues with precision.

## Improvements

Based on the limitations but also on the overall use of the application,
some improvements are:

- Add different API to fetch share data that allow global stocks;
- Add go package to better handle cash values and calculations, like:
  - github.com/shopspring/decimal
  - github.com/Rhymond/go-money
- Allow selection of different LLM 
- Add external common packages to re-use code later projects 
- Maybe a server mode
