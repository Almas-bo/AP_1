# Decisions

> DRAFT written with AI help. Rewrite every answer in your own words before submitting.

## 1. Map in Library, slice in BankAccount

`Library` (library/library.go) keeps books in `map[string]Book` because every operation
(`AddBook`, `BorrowBook`, `ReturnBook`) looks a book up by its ID, and a map does that in one
step and makes the duplicate-ID check in `AddBook` trivial. `BankAccount` (bank/bank.go) keeps
`[]Transaction` because history is a sequence: order matters and the same amount can appear twice.
If I swapped them, finding a book would need a loop over the whole slice and the duplicate check
would be a loop too; a map of transactions would lose the order, and printing history in
`case "4"` of bank/menu.go would come out in random order.

## 2. A method that needs a pointer receiver

`Deposit` in bank/bank.go must be `func (a *BankAccount)`. With a value receiver it gets a copy
of the account: it changes the copy's `Balance` and appends to the copy's `Transactions`, then the
copy is thrown away, so the real balance stays the same. I checked it by changing the receiver to
`(a BankAccount)`, depositing 1000 and choosing Balance: it printed 0.00 instead of 1000.00.

## 3. How ListEmployees prints the right details

`Company` (company/company.go) stores `map[uint64]Employee`, where `Employee` is an interface with
`GetDetails() string`. An interface value remembers its concrete type, so `e.GetDetails()` in
`ListEmployees` calls `FullTimeEmployee.GetDetails` or `PartTimeEmployee.GetDetails` at run time.
`ListEmployees` cannot read fields directly: adding `e.MonthlySalary` gave the build error
`e.MonthlySalary undefined (type Employee has no field or method MonthlySalary)`.

## 4. Change request: list available books in the order they were added

A map has no order, so `ListAvailableBooks` returns books in random order. I would add a field
`order []string` to `Library`, append `b.ID` to it in `AddBook` after the duplicate check, and
change `ListAvailableBooks` to loop over `l.order`, look each ID up in `l.books` and keep the ones
with `IsBorrowed == false`. The map stays for fast lookup by ID; the slice only remembers the order.

## 5. Checkpoint

TODO: write who reviewed your code (or that it was a self-check), what they found, and what you
changed after it.
