package services

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"finly/backend/domain"
)

var (
	ErrInvalidExpense   = errors.New("invalid expense")
	ErrExpenseNotFound  = errors.New("expense not found")
	ErrCategoryNotFound = errors.New("category not found")
)

const dateLayout = "2006-01-02"

type ExpenseInput struct {
	Name     string
	Amount   float64
	Date     string
	Category string
}

func (input ExpenseInput) expense(id string) (domain.Expense, error) {
	expense := domain.Expense{ID: id, Name: strings.TrimSpace(input.Name), Amount: input.Amount, Date: strings.TrimSpace(input.Date)}
	if _, err := time.Parse(dateLayout, expense.Date); err != nil || expense.Name == "" || !(expense.Amount > 0) || math.IsInf(expense.Amount, 0) {
		return domain.Expense{}, ErrInvalidExpense
	}
	return expense, nil
}

// CreateExpense adds an expense to the active month. Without a date it is
// dated today.
func CreateExpense(state *domain.Store, input ExpenseInput) (domain.Expense, error) {
	if strings.TrimSpace(input.Date) == "" {
		input.Date = time.Now().Format(dateLayout)
	}
	expense, err := input.expense(newID())
	if err != nil {
		return domain.Expense{}, err
	}
	month := Month(state, state.ActiveMonth)
	target, category, ok := findCategory(&month, input.Category)
	if !ok {
		return domain.Expense{}, ErrCategoryNotFound
	}
	expense.Category = category
	*target = append(*target, expense)
	state.Months[state.ActiveMonth] = month
	return expense, nil
}

// UpdateExpense changes an expense of the active month and moves it when its
// category changed.
func UpdateExpense(state *domain.Store, id string, input ExpenseInput) error {
	expense, err := input.expense(id)
	if err != nil {
		return err
	}
	month := Month(state, state.ActiveMonth)
	source := findExpense(&month, id)
	if source == nil {
		return ErrExpenseNotFound
	}
	target, category, ok := findCategory(&month, input.Category)
	if !ok {
		return ErrCategoryNotFound
	}
	expense.Category = category
	if source == target {
		(*source)[expenseIndex(*source, id)] = expense
	} else {
		*source = withoutExpense(*source, id)
		*target = append(*target, expense)
	}
	state.Months[state.ActiveMonth] = month
	return nil
}

// DeleteExpense removes an expense from the active month.
func DeleteExpense(state *domain.Store, id string) {
	month := Month(state, state.ActiveMonth)
	if source := findExpense(&month, id); source != nil {
		*source = withoutExpense(*source, id)
		state.Months[state.ActiveMonth] = month
	}
}

// findExpense returns the list that contains the expense, or nil.
func findExpense(month *domain.MonthData, id string) *[]domain.Expense {
	for i := range month.Budgets {
		if expenseIndex(month.Budgets[i].Expenses, id) >= 0 {
			return &month.Budgets[i].Expenses
		}
	}
	if expenseIndex(month.StandardExpenses, id) >= 0 {
		return &month.StandardExpenses
	}
	return nil
}

// findCategory returns the list for new expenses of a category and the
// category's exact name. Standard expenses may carry a category without a budget.
func findCategory(month *domain.MonthData, category string) (*[]domain.Expense, string, bool) {
	category = strings.TrimSpace(category)
	if category == "" {
		return &month.StandardExpenses, "", true
	}
	for i := range month.Budgets {
		if name := categoryName(month.Budgets[i]); strings.EqualFold(name, category) {
			return &month.Budgets[i].Expenses, name, true
		}
	}
	for _, expense := range month.StandardExpenses {
		if name := strings.TrimSpace(expense.Category); strings.EqualFold(name, category) {
			return &month.StandardExpenses, name, true
		}
	}
	return nil, "", false
}

func expenseIndex(expenses []domain.Expense, id string) int {
	return slices.IndexFunc(expenses, func(expense domain.Expense) bool { return expense.ID == id })
}

func withoutExpense(expenses []domain.Expense, id string) []domain.Expense {
	return slices.DeleteFunc(slices.Clone(expenses), func(expense domain.Expense) bool { return expense.ID == id })
}

// categoryName is the name under which a budget collects expenses.
func categoryName(budget domain.Budget) string {
	return textOr(budget.Category, budget.Name)
}

func textOr(text, fallback string) string {
	if text = strings.TrimSpace(text); text != "" {
		return text
	}
	return strings.TrimSpace(fallback)
}

func newID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}
