# Assignment 1 - Go Basics

A Go program with four small packages (`library`, `shapes`, `company`, `bank`) and a top-level menu in `main.go`.

## How to run

You need Go installed. From the project folder:

```bash
go run .
```

To check the code:

```bash
gofmt -l .
go vet ./...
```

Both commands print nothing when everything is fine.

## Project structure

```text
assignment1/
├── go.mod
├── main.go        top-level menu
├── library/       books, borrow and return
├── shapes/        Shape interface and four shapes
├── company/       Employee interface, full-time and part-time employees
├── bank/          one bank account with transaction history
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Sample sessions

### 1. Library

```text
1. Library 2. Shapes 3. Company 4. Bank 0. Exit
> 1

=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: x
Author: y
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 4
No available books.
> 3
ID: B1
Book returned.
> 4
B1 | The Go Programming Language | Donovan
> 0
```

### 2. Shapes

```text
1. Library 2. Shapes 3. Company 4. Bank 0. Exit
> 2

=== Shapes ===
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### 3. Company

The program adds two employees, tries to add a third one with an existing ID, and lists everyone.
The order of the employee lines can change between runs, because Go does not guarantee map iteration order.

```text
1. Library 2. Shapes 3. Company 4. Bank 0. Exit
> 3

=== Company ===
Error: employee with ID 1 already exists
Full-time #1 Alice, monthly salary: 3000.00
Part-time #2 Bob, 80.0 h x 12.50 = 1000.00
```

### 4. Bank

```text
1. Library 2. Shapes 3. Company 4. Bank 0. Exit
> 4

Account holder name: Assiya

=== Bank ===
1. Deposit 2. Withdraw 3. Balance 4. History 0. Back
> 1
Amount: 0
Error: deposit must be greater than 0
> 1
Amount: 50
Deposited.
> 2
Amount: 100
Error: not enough money, balance is 50.00
> 2
Amount: 20
Withdrawn.
> 3
Account 1001 (Assiya), balance: 30.00
> 4
1. deposit 50.00
2. withdrawal 20.00
> 0
```

Only successful operations are saved in the history.