# Decisions

## 1. Why a map in Library and a slice in BankAccount

In `library/library.go`, `Library.Books` is a `map[string]Book` because books are always looked up by their ID (in `AddBook`, `BorrowBook`, and `ReturnBook`). Checking `l.Books[id]` is direct and prevents duplicate IDs cleanly. If it were a slice, I would have to loop through all books every time to find one by ID or check if it already exists, which is slower and adds more code.

In `bank/bank.go`, `BankAccount.Transactions` is a `[]Transaction` slice because transaction history is a log where the order of operations matters. I only append new successful transactions to the end and print them in order in `RunMenu`. If it were a map, Go would not keep the insertion order, so printing the history would show deposits and withdrawals in a random order, and I would also have to invent a key for each transaction.

## 2. Pointer receiver method and what breaks with a value receiver

In `bank/bank.go`, `Deposit` (and `Withdraw`) uses a pointer receiver `(a *BankAccount)` because it changes `a.Balance` and appends a new item to `a.Transactions`. If I remove the `*` and use a value receiver `(a BankAccount)`, Go passes a copy of the struct into the method, so all changes happen only on that copy and are lost when the method returns.

To test this, I temporarily removed `*` from `func (a *BankAccount) Deposit(amount float64)`, ran the Bank menu, deposited `50`, and saw that the program still printed `"Deposited."` with no error. However, checking the balance showed `0.00`, and checking the history printed `"No transactions yet."`. After seeing this, I put the `*` receiver back.

## 3. How ListEmployees prints the right details without knowing the type

In `company/company.go`, `Company.Employees` stores values of the `Employee` interface type (`map[uint64]Employee`), which requires a `GetDetails() string` method. Both `FullTimeEmployee` and `PartTimeEmployee` implement this method in their own way.

Inside `ListEmployees`, the loop calls `fmt.Println(e.GetDetails())` on each interface value `e`. Go dispatches the call at runtime based on the concrete type stored inside `e`, so it runs `FullTimeEmployee.GetDetails()` for Alice and `PartTimeEmployee.GetDetails()` for Bob without any `if` statements or type switches.

## 4. Change request: listing available books in the order they were added

A plain `for _, b := range l.Books` loop in `library/library.go` cannot guarantee insertion order because Go randomizes map iteration order. To support listing available books in the order they were added, I would add a new field `Order []string` to the `Library` struct to store book IDs in insertion order.

Then I would update `AddBook` to append `b.ID` to `l.Order` after adding the book to the map. Finally, I would change `ListAvailableBooks` to loop over `l.Order`, look up each book with `l.Books[id]`, and append it to `available` only if `!b.IsBorrowed`.

## 5. Checkpoint feedback and what changed

During the week 2 checkpoint on 19.12.2026, my reviewer Alua ran all four official checks and the full requirements sweep (P1–P2, L1–L7, S1–S3, C1–C5, B1–B6) — everything passed with OK. She noted `ListAvailableBooks` as the clearest name because its purpose is immediately obvious, and `Type` in `Transaction` as the least clear name (suggesting `TransactionType` instead). The Hexagon task from the change race (3/3 tests passed in 7:34) was only a practice exercise and was not added to the final submission. Because no bugs or missing requirements were found in class, I did not change the code after the checkpoint, and only kept the project clean and updated the documentation files.