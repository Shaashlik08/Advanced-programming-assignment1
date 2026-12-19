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
## Checkpoint – week 2 practice, 19.12.2026

Assiya, Aitbayeva. Reviewer: Alua.

### Summary

- Ping-pong: answered 3 card(s) (✓ 2, ~ 1, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 7:29, 0 hint(s) – Lost side.
- Change race: Hexagon – 3/3 tests in 7:34.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks, i immediately understand that it returns all available books
- The least clear name, and why: Type, i would rename it to TransactionType because it makes the purpose of the field clearer

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                  | Req. | Topic      | Result | My prediction                                                                                                                                   | Did what A1 asks |
| --------------------- | ---- | ---------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| 3-4-5                 | S2   | Interfaces | ~      | Rectangle area: 12.00 perimeter: 14.00 Circle area: 3.14 perimeter: 6.28 Square area: 4.00 perimeter: 8.00 Triangle area: 6.00 perimeter: 12.00 | –                |
| Which GetDetails?     | C5   | Interfaces | ✓      | –                                                                                                                                               | –                |
| One loop, four shapes | S3   | Interfaces | ✓      | –                                                                                                                                               | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                                | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                                                               | ✓      |
| The exact error message when you borrow a book that does not exist.            | book B7 not found (in the code: book %s not found)                                                                       | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw and GetBalance, all three use the pointer receiver *BankAccount                                        | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | With a type switch: switch s.(type) sets name to "Rectangle", "Circle", "Square" or "Triangle", and fmt.Printf prints it | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]Employee: the key is uint64, the value is the Employee interface                                              | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(I did not change anything)