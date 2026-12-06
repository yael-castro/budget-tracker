package business

import "context"

type (
	ReportLogic interface {
		ReportExpense(ctx context.Context) error
	}
)

type (
	AmountRepository interface {
		GetBudget(ctx context.Context) (AmountTable, error)
		GetExpenses(ctx context.Context) (AmountTable, error)
	}

	AmountRepositoryV2 interface {
		GetBudget(context.Context) (Budget, error)
		GetExpenseFromDir(context.Context) (Expense, error)
		GetExpenseFromFile(context.Context) (Expense, error)
	}

	FileRepository interface {
		BackupExpense(ctx context.Context) error
		SaveExpense(context.Context, Expense) error
		SaveExpenseReport(context.Context, ExpenseReport) error
		SaveFinancialHealth(context.Context, FinancialHealth) error
	}
)
