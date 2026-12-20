# Assignment 1 – Go Basics

One Go module with four packages: `library`, `shapes`, `company`, `bank`.
`main.go` shows a top-level menu and runs the chosen exercise.

## How to run

```bash
go run .
go vet ./...
```

Top menu: `1` Library, `2` Shapes, `3` Company, `4` Bank, `0` Exit.

## Sample sessions

### 1. Library

```
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Another
Author: Someone
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

### 2. Shapes

```
=== Shapes ===
Rectangle  area:  12.00  perimeter:  14.00
Circle     area:   3.14  perimeter:   6.28
Square     area:   4.00  perimeter:   8.00
Triangle   area:   6.00  perimeter:  12.00
```

### 3. Company

```
=== Company ===
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aida | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Timur | Rate: 2500.00/h | Hours: 80.0 | Pay: 200000.00
Full-time | ID: 3 | Name: Dana | Monthly salary: 520000.00
```

### 4. Bank

```
=== Bank (KZ001, Almas) ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 1000
Deposited 1000.00.
> 2
Amount: 5000
Error: insufficient funds: balance 1000.00, requested 5000.00
> 2
Amount: 300
Withdrew 300.00.
> 3
Balance: 700.00
> 4
1. deposit     1000.00
2. withdraw     300.00
```
