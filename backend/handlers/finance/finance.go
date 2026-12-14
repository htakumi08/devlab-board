package finance

import (
	"errors"
	"net/http"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	domain "app/finance"
	"app/handlers"
	"app/models"
	"app/services"
)

func Summary(r *web.Request) *web.Response {
	result, err := services.From(r).Finance.Summary(r, auth.User[models.User](r).ID)
	if err != nil {
		return handlers.Error(http.StatusInternalServerError, "finance_summary_unavailable", "Finance概要を取得できませんでした")
	}
	return web.JSON(map[string]domain.Summary{"summary": result})
}

func Accounts(r *web.Request) *web.Response {
	accounts, err := services.From(r).Finance.Accounts(r, auth.User[models.User](r).ID)
	if err != nil {
		return handlers.Error(http.StatusInternalServerError, "finance_accounts_unavailable", "Finance口座一覧を取得できませんでした")
	}
	if accounts == nil {
		accounts = []domain.Account{}
	}
	return web.JSON(map[string][]domain.Account{"accounts": accounts})
}

func Account(r *web.Request) *web.Response {
	detail, err := services.From(r).Finance.Account(r, auth.User[models.User](r).ID, r.PathValue("accountId"))
	if errors.Is(err, domain.ErrAccountNotFound) {
		return handlers.Error(http.StatusNotFound, "finance_account_not_found", "口座が見つかりません")
	}
	if err != nil {
		return handlers.Error(http.StatusInternalServerError, "finance_account_unavailable", "Finance口座を取得できませんでした")
	}
	if detail.RecentTransactions == nil {
		detail.RecentTransactions = []domain.Transaction{}
	}
	return web.JSON(struct {
		Account            domain.Account       `json:"account"`
		RecentTransactions []domain.Transaction `json:"recentTransactions"`
	}{Account: detail.Account, RecentTransactions: detail.RecentTransactions})
}

func Transactions(r *web.Request) *web.Response {
	request, ok := parseTransactionListRequest(r.URL.RawQuery)
	if !ok {
		return handlers.Error(http.StatusBadRequest, "finance_transactions_invalid_query", "取引一覧の指定が正しくありません")
	}
	page, err := services.From(r).Finance.Transactions(r, auth.User[models.User](r).ID, request)
	if errors.Is(err, domain.ErrInvalidTransactionQuery) {
		return handlers.Error(http.StatusBadRequest, "finance_transactions_invalid_query", "取引一覧の指定が正しくありません")
	}
	if err != nil {
		return handlers.Error(http.StatusInternalServerError, "finance_transactions_unavailable", "Finance取引一覧を取得できませんでした")
	}
	if page.Transactions == nil {
		page.Transactions = []domain.Transaction{}
	}
	return web.JSON(page)
}

func parseTransactionListRequest(rawQuery string) (domain.TransactionListRequest, bool) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return domain.TransactionListRequest{}, false
	}
	for key, entries := range values {
		if !isTransactionQueryKey(key) || len(entries) != 1 || entries[0] == "" {
			return domain.TransactionListRequest{}, false
		}
	}
	return domain.TransactionListRequest{
		AccountID: queryValue(values, "account_id"), DateFrom: queryValue(values, "date_from"),
		DateTo: queryValue(values, "date_to"), Category: queryValue(values, "category"),
		Direction: queryValue(values, "direction"), Status: queryValue(values, "status"),
		Sort: queryValue(values, "sort"), Cursor: queryValue(values, "cursor"), Limit: queryValue(values, "limit"),
	}, true
}

func isTransactionQueryKey(key string) bool {
	switch key {
	case "account_id", "date_from", "date_to", "category", "direction", "status", "sort", "cursor", "limit":
		return true
	default:
		return false
	}
}

func queryValue(values url.Values, key string) *string {
	entries, ok := values[key]
	if !ok {
		return nil
	}
	value := entries[0]
	return &value
}

func Categories(r *web.Request) *web.Response {
	categories, err := services.From(r).Finance.Categories(r)
	if err != nil {
		return handlers.Error(http.StatusInternalServerError, "finance_categories_unavailable", "Financeカテゴリーを取得できませんでした")
	}
	if categories == nil {
		categories = []domain.Category{}
	}
	return web.JSON(map[string][]domain.Category{"categories": categories})
}

func SpendingSummary(r *web.Request) *web.Response {
	request, ok := parseSpendingSummaryRequest(r.URL.RawQuery)
	if !ok {
		return handlers.Error(http.StatusBadRequest, "finance_spending_summary_invalid_query", "支出集計の期間指定が正しくありません")
	}
	summary, err := services.From(r).Finance.SpendingSummary(r, auth.User[models.User](r).ID, request)
	if errors.Is(err, domain.ErrInvalidSpendingQuery) {
		return handlers.Error(http.StatusBadRequest, "finance_spending_summary_invalid_query", "支出集計の期間指定が正しくありません")
	}
	if err != nil {
		return handlers.Error(http.StatusInternalServerError, "finance_spending_summary_unavailable", "Finance支出集計を取得できませんでした")
	}
	if summary.Currencies == nil {
		summary.Currencies = []domain.SpendingCurrency{}
	}
	return web.JSON(map[string]domain.SpendingSummary{"spendingSummary": summary})
}

func parseSpendingSummaryRequest(rawQuery string) (domain.SpendingSummaryRequest, bool) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil || len(values) != 2 {
		return domain.SpendingSummaryRequest{}, false
	}
	for key, entries := range values {
		if (key != "date_from" && key != "date_to") || len(entries) != 1 || entries[0] == "" {
			return domain.SpendingSummaryRequest{}, false
		}
	}
	dateFrom, hasDateFrom := values["date_from"]
	dateTo, hasDateTo := values["date_to"]
	if !hasDateFrom || !hasDateTo {
		return domain.SpendingSummaryRequest{}, false
	}
	return domain.SpendingSummaryRequest{DateFrom: dateFrom[0], DateTo: dateTo[0]}, true
}
