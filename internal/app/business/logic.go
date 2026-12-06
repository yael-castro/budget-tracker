package business

import (
	"context"
)

func NewReportLogic(fileRepo FileRepository, amountRepo AmountRepositoryV2) ReportLogic {
	return reportLogic{
		fileRepo:   fileRepo,
		amountRepo: amountRepo,
	}
}

type reportLogic struct {
	fileRepo   FileRepository
	amountRepo AmountRepositoryV2
}

func (l reportLogic) ReportExpense(ctx context.Context) error {
	// Getting monthly budget
	budget, err := l.amountRepo.GetBudget(ctx)
	if err != nil {
		return err
	}

	// Getting monthly expense
	expense, existsFile, err := l.getExpense(ctx)
	if err != nil {
		return err
	}

	// Updating expense file
	err = l.saveExpenseReport(ctx, expense, existsFile)
	if err != nil {
		return err
	}

	// Generating reports
	expenseReport := NewExpenseReport(budget, expense)
	healthReport := expenseReport.FinancialHealth()

	// Generating expense report
	err = l.fileRepo.SaveExpenseReport(ctx, expenseReport)
	if err != nil {
		return err
	}

	// Saving financial health
	return l.fileRepo.SaveFinancialHealth(ctx, healthReport)
}

func (l reportLogic) saveExpenseReport(ctx context.Context, expense Expense, existsFile bool) error {
	if !existsFile {
		err := l.fileRepo.SaveExpense(ctx, expense.Order())
		if err != nil {
			return err
		}
	}

	err := l.fileRepo.BackupExpense(ctx)
	if err != nil {
		return err
	}

	return l.fileRepo.SaveExpense(ctx, expense.Order())
}

func (l reportLogic) getExpense(ctx context.Context) (Expense, bool, error) {
	// TODO: validate the correct error
	expense, err := l.amountRepo.GetExpenseFromFile(ctx)
	if err == nil {
		// Generating backup of expense file
		return expense, true, nil
	}

	expense, err = l.amountRepo.GetExpenseFromDir(ctx)
	if err == nil {
		return expense, false, nil
	}

	return nil, false, err
}
