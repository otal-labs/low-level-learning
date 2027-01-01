package toolchain

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

// sentences say in plain words what the messages mean that a beginner meets most, the first that fits. $1 and so on are from the
// message. Where the message alone leaves it open, line has to be found in the line it names. What is not surely meant has no
// sentence: a wrong explanation is worse than none.
var sentences = []struct{ message, line, plain string }{
	// A few ways of writing that the compiler answers with many different messages.
	{``, `^include\b`, "`#` is missing in front of `include`."},
	{`^expected |^suggest `, `\bfor\s*\([^;:]*,[^;:]*\)`, "The three parts of a `for` have `;` between them, and not `,`."},
	{`^expected (?:primary-)?expression before ‘<’`, `=<`, "Less or equal is written `<=`."},
	{`^expected (?:primary-)?expression before ‘>’`, `=>`, "Greater or equal is written `>=`."},
	{`^suggest parentheses around assignment`, `=!`, "`=!` stores a value. Write `!=` to ask whether two values are different."},
	{`^stray ‘\\`, `[“”‘’„]`, "This line has a curly quote. Code needs the straight ones, `\"` and `'`."},
	{`^stray ‘\\`, `[\x{00a0}\x{2000}-\x{200f}\x{202f}\x{2060}\x{3000}\x{feff}]`, "Something came along with copied text that only looks like a space, or like nothing. Delete the spaces in this line and type them again."},

	{``, `\b(?:elif|elseif)\b`, "The word for another condition is `else if`, in two words."},
	{`before numeric constant`, `\d,\d`, "A number has no `,` in it. The sign in front of a fraction is a `.`"},
	{`^expected .* before ‘-’`, `^[\w:]+ \w+-\w`, "A name cannot have a `-` in it, but a `_`."},
	{`^two or more data types|^expected (?:unqualified-id|initializer) before`, `\b(?:int|double|char|float|bool) (?:int|double|char|float|long|short|return|for|while|if|else|do|case|switch|default|new|class)\b`, "A word that the language keeps for itself cannot be a name."},

	{`^‘then’|before ‘then’`, ``, "There is no `then`. What to do comes right behind the condition."},
	{`before (?:‘\[’|numeric constant)`, `\b(?:int|double|char|float|bool)\s*\[\d*\]\s*\w`, "`[ ]` stands behind the name of an array, and not behind its type."},
	{`before ‘==’`, `\b(?:int|double|char|float|bool|auto|std::string) \w+\s*==`, "`==` compares. A variable gets its first value with a single `=`."},

	// Names.
	{`^‘(\w+)’ (?:undeclared|was not declared in this scope).*; did you mean ‘(\w+)’`, ``, "There is no `$1` here. Did you mean `$2`?"},
	{`^‘(\w+)’ (?:undeclared|was not declared in this scope)`, ``, "There is no `$1` here. Check the spelling, and that it is made above this line."},
	{`^implicit declaration of function ‘(\w+)’; did you mean ‘(\w+)’`, ``, "There is no function `$1` here. Did you mean `$2`?"},
	{`^implicit declaration of function ‘(\w+)’`, ``, "There is no function `$1` here. Check the spelling, and that it is declared above this line."},
	{`^unknown type name ‘(\w+)’; use ‘struct’ keyword`, ``, "In C the name of this type is `struct $1`, with both words."},
	{`^unknown type name ‘string’`, ``, "C has no type `string`. A text is an array of `char`."},
	{`^unknown type name ‘(\w+)’; did you mean ‘(\w+)’`, ``, "There is no type `$1` here. Did you mean `$2`?"},
	{`^unknown type name ‘(\w+)’`, ``, "There is no type `$1` here. Check the spelling, and that it is made above this line."},
	{`^‘(\w+)’ is not a member of ‘std’`, ``, "There is no `std::$1` here. Check the spelling, and that the right `#include` is at the top."},
	{`^‘(?:class |struct )?([^’<]+)(?:<.*>)?’ has no member named ‘(\w+)’; did you mean ‘(\w+)’`, ``, "`$1` has no `$2`. Did you mean `$3`?"},
	{`^‘(?:class |struct )?([^’<]+)(?:<.*>)?’ has no member named ‘(\w+)’`, ``, "`$1` has no `$2`."},
	{`^request for member ‘(\w+)’ in ‘([^’]+)’, which is of pointer type|^‘([^’]+)’ is a pointer; did you mean to use ‘->’`, ``, "`$2$3` is a pointer. `->` leads to its members, and not `.`."},
	{`^invalid type argument of ‘->’ \(have ‘[^’*]+’\)|^base operand of ‘->’ has non-pointer type`, ``, "`->` follows a pointer, and this is none. Its members are reached with `.`."},
	{`^request for member ‘\w+’ in ‘([^’]+)’, which is of non-class type ‘[^’]+\(\)’`, ``, "With `()` behind it, `$1` is taken for the declaration of a function. Without them it is a variable."},
	{`^request for member ‘(\w+)’ in ‘([^’]+)’, which is of non-class type ‘([^’]+)’`, ``, "`$2` is of type `$3`, and that has no `$1`."},
	{`^‘(?:\w+::)*(\w+)\([^’]*’ is private within this context`, ``, "The constructor of `$1` is private, so only the class itself can use it."},
	{`^‘[^’]*?(\w+)(?:\([^’]*)?’ is protected within this context`, ``, "`$1` is protected, so only the class and those that come from it can use it."},
	{`^cannot call member function ‘[^’(]*?(\w+)\([^’]*’ without object`, ``, "`$1` belongs to an object, so an object and a `.` stand in front of it."},
	{`marked ‘override’, but does not override`, ``, "No base class has a virtual function exactly like this one. Compare the name, the parameters and `const`."},
	{`^‘[^’]*?(\w+)(?:\([^’]*)?’ is private within this context`, ``, "`$1` is private, so only the class itself can use it."},
	{`^‘(\w+)’ is not captured`, ``, "The lambda does not know `$1`. What it may use from outside stands between `[` and `]`."},

	{`^reference to ‘(\w+)’ is ambiguous`, ``, "Two different things are called `$1` here. Does one of them come in through a `using namespace`?"},
	{`^ISO C\+\+ forbids declaration of ‘parameter’ with no type`, ``, "Between this `(` and its `)` a type is missing."},
	{`^ISO C\+\+ forbids declaration of ‘(\w+)’ with no type`, ``, "In front of `$1` a type is missing."},
	{`^‘\w+’ (?:in namespace ‘std’ )?does not name a type`, `^[\w:.\[\]]+\s*(?:=|\+|-|\(|<<|>>)`, "This line stands outside of every function. Is there a `}` too many above it, or a `{` missing?"},
	{`^‘(\w+)’ does not name a type; did you mean ‘(\w+)’`, ``, "There is no type `$1` here. Did you mean `$2`?"},
	{`^‘(\w+)’ does not name a type`, ``, "There is no type `$1` here. Check the spelling, and that it is made above this line."},

	// Reading, printing and texts.
	{`^no match for ‘operator<<’ \(operand types are ‘std::(?:basic_)?i`, ``, "`<<` prints. To read, the arrows are `>>`, and point into the variable."},
	{`^no match for ‘operator>>’ \(operand types are ‘std::(?:basic_)?o`, ``, "`>>` reads. To print, the arrows are `<<`, and point away from the value."},
	{`^no match for ‘operator>>’ \(operand types are ‘std::istream’`, `\bendl\b`, "Behind `>>` stands a variable to read into. `std::endl` is only for printing."},
	{`^no match for ‘operator>>’ \(operand types are ‘std::istream’ and ‘const char ?\[`, ``, "Behind `>>` stands a variable to read into, and this is a fixed text."},
	{`^no match for ‘operator>>’ \(operand types are ‘std::istream’ and ‘const `, ``, "This is `const`, so nothing can be read into it."},
	{`^no match for ‘operator>>’ \(operand types are ‘std::istream’ and ‘(std::(?:vector|array|map|set|span))<`, ``, "`>>` reads one value at a time, and not a whole `$1`."},
	{`^no match for ‘operator>>’ \(operand types are ‘std::istream’ and ‘\w[\w ]* ?\[`, ``, "`>>` reads one value at a time, and not a whole array."},
	{`^right operand of comma operator has no effect`, `\bcout\b`, "What stands behind the `,` is not printed. Between two things to print stands `<<`."},
	{`^no match for ‘operator<<’ \(operand types are ‘std::ostream’ and ‘void’`, ``, "This function returns nothing, so there is nothing to print."},
	{`^no match for ‘operator<<’ \(operand types are ‘std::ostream’ and ‘(std::(?:vector|array|map|set|span|optional|pair))<`, ``, "`<<` cannot print a whole `$1`, only the values in it."},
	{`^no match for ‘operator(<<|>>)’ \(operand types are ‘std::[io]stream’ and ‘(\w+)’`, ``, "`$1` does not know what to do with a whole `$2`. It knows numbers, characters and texts."},
	{`^no match for ‘operator(==|!=|<|>|<=|>=)’ \(operand types are ‘std::ostream’`, `<<`, "`<<` comes before `$1`. Put the comparison between `(` and `)`."},
	{`^no match for ‘operator[<>]’ \(operand types are ‘std::[io]stream’`, ``, "`<<` prints and `>>` reads: both are two arrows."},
	{`^invalid operands of types ‘[^’]+’ and ‘[^’]+’ to binary ‘operator<<’`, `\bcout\b.*(?:[=!]=|[^<]<=?[^<=]|[^>]>=?[^>]|\?|&&|\|\|)`, "`<<` comes before a comparison. Put what belongs together between `(` and `)`."},
	{`^ISO C\+\+ forbids comparison between pointer and integer|^comparison between pointer and integer`, `[=!]=\s*"|"\s*[=!]=`, "What stands between `\"` is a whole text. A single character stands between `'` and `'`, and a number alone."},
	{`^ISO C\+\+ forbids comparison between pointer and integer|^comparison between pointer and integer`, ``, "This compares an address with a number."},
	{`^no match for ‘operator[=!]=’ \(operand types are ‘(?:const )?std::string’ and ‘char’`, ``, "This compares a whole text with a single character. A text stands between `\"` and `\"`."},
	{`^no match for ‘operator[=!]=’ \(operand types are ‘(?:const )?std::string’ and ‘(?:int|double|float|long int|long unsigned int)’`, ``, "This compares a text with a number."},
	{`^invalid operands of types ‘const char ?\[\d+\]’ and ‘const char ?\[\d+\]’ to binary ‘operator\+’`, ``, "`+` does not join two texts between quotes. One of them has to be a `std::string`."},
	{`^invalid operands to binary (==|!=) \(have ‘struct (\w+)’`, ``, "`$1` cannot compare a whole `struct $2`. Its members are compared one at a time."},
	{`^no match for ‘operator(==|!=|<|>|<=|>=)’ \(operand types are ‘(\w+)’ and ‘(\w+)’`, ``, "`$1` does not know how to compare a `${2}` with a `${3}`."},
	{`^initializer-string for .* is too long`, ``, "The text does not fit into the array. Behind its last letter a zero needs a place too."},
	{`^invalid operands to binary \+ \(have ‘(?:const )?char \*’ and ‘(?:const )?char \*’\)`, ``, "In C, `+` does not join texts."},
	{`^no match for ‘operator\+’ \(operand types are ‘(?:const )?std::string’ and ‘(?:int|double|float|long int|long unsigned int)’`, ``, "`+` joins a text only with another text, and this is a number."},
	{`^comparison with string literal results in unspecified`, ``, "For such a text, `==` compares only where it lies in memory, and not its letters."},
	{`^(?:character constant too long|multi-character character constant)`, ``, "Between `'` and `'` stands a single character. A text stands between `\"` and `\"`."},
	{`^missing terminating " character`, ``, "On this line a text is opened with `\"` and not closed."},
	{`^missing terminating > character`, ``, "The name after `#include <` needs a `>` at its end."},
	{`^unterminated comment`, ``, "This comment begins with `/*` and has no `*/` at its end."},

	// printf and scanf.
	{`^format ‘%[^’]*[^sp’]’ expects argument of type ‘[\w ]+\*’, but argument \d+ has type ‘(?:int|char|double|float|(?:long|short|unsigned|signed)[\w ]*|size_t)’`, ``, "`scanf` has to know where to put the value. Write `&` in front of the variable."},
	{`^format ‘(%[^’]*s)’ expects argument of type ‘char ?\*’, but argument \d+ has type ‘char ?\(\*\)`, ``, "For `$1`, the name of the array is the place already. It needs no `&`."},
	{`^format ‘(%[^’]*)’ expects argument of type ‘([^’*]+)’, but argument \d+ has type ‘[^’]+\*’`, `printf.*&`, "`&` gives the address of a variable. To print its value with `$1`, leave it out."},
	{`^format ‘(%[^’]*)’ expects argument of type ‘(?:const )?char ?\*’, but argument \d+ has type ‘std::string’`, ``, "`$1` is for a text of C, and a `std::string` is another type. `std::cout` can print it."},
	{`^format ‘(%[^’]*)’ expects argument of type ‘(?:const )?char ?\*’, but argument \d+ has type ‘([^’{]+)’`, ``, "`$1` is for a text, but the value given for it is of type `$2`."},
	{`^format ‘(%[^’]*c)’ expects argument of type ‘int’, but argument \d+ has type ‘(?:const )?char ?\*’`, ``, "`$1` is for a single character, but the value given for it is a text."},
	{`^format ‘(%[^’]*)’ expects argument of type ‘([^’]+)’, but argument \d+ has type ‘([^’{]+)’`, ``, "`$1` is for a value of type `$2`, but the value given for it is of type `$3`."},
	{`^format ‘(%[^’]*)’ expects a matching`, ``, "The text has a `$1`, but there is no value for it after the text."},
	{`^too many arguments for format`, ``, "There are more values than places with `%` in the text."},
	{`^format not a string literal and no format arguments`, ``, "A `%` in this text would go wrong. The first thing between the `( )` is best a text between quotes, such as `\"%s\"`."},
	{`^passing argument \d+ of ‘(\w+)’ discards ‘const’`, ``, "`$1` may change what it gets here, and this is `const`."},
	{`^(?:initialization|assignment) discards ‘const’`, ``, "This is `const`, and through the pointer it could be changed."},
	{`^passing argument 1 of ‘(f?printf|scanf|puts)’ makes pointer from integer`, ``, "The first value for `$1` is not a number."},

	// Values and their types.
	{`^(?:initialization of|assignment to) ‘int’ from ‘(?:const )?char \*’|^invalid conversion from ‘const char\*’ to ‘int’`, ``, "This is text, but a whole number belongs here."},
	{`^(?:initialization of|assignment to) ‘char’ from ‘(?:const )?char \*’|^invalid conversion from ‘(?:const )?char\*’ to ‘char’`, ``, "This is text, but a single character belongs here. One character stands between `'` and `'`."},
	{`^(?:initialization of|assignment to) ‘([^’]+) \*’ from ‘(?:int|char|long int)’ makes pointer|^invalid conversion from ‘int’ to ‘([^’]+)\*’`, ``, "A pointer needs the address of something, and this is a plain number."},
	{`^(?:initialization of|assignment to) ‘(int|char|long int)’ from ‘[^’]+ \*’ makes integer|^invalid conversion from ‘[^’]+\*’ to ‘(int|char|long int)’`, ``, "This is an address, but an `$1$2` belongs here."},
	{`^invalid conversion from ‘const char\*’ to ‘char\*’|^ISO C\+\+ forbids converting a string constant`, ``, "This text must not be changed, so a pointer to it is a `const char*`."},
	{`^could not convert ‘[^’]+’ from ‘<brace-enclosed initializer list>’ to ‘([^’]{1,40})’`, ``, "These values do not make a `$1`. Is one of them of another type?"},
	{`^no match for ‘operator=’ \(operand types are ‘([^’]{1,40})’ and ‘([^’<]{1,40})’`, ``, "Here belongs a value of type `$1`, and this one is of type `$2`."},
	{`^no match for call to ‘\(std::(?:vector|array|string)`, ``, "`( )` calls a function. The index of an element stands between `[` and `]`."},
	{`^cannot bind non-const lvalue reference of type`, ``, "This reference needs a variable that it can change, and here is only a value."},
	{`^binding reference of type ‘[^’]+’ to ‘const [^’]+’ discards`, ``, "This is `const`, and through the reference it could be changed."},
	{`^‘(\w+)’ declared as reference but not initialized`, ``, "`$1` is a reference. It has to be told right here which variable it stands for."},
	{`^uninitialized ‘const (\w+)’`, ``, "`$1` is `const`, so it has to get its value right here."},
	{`^declaration of ‘auto (\w+)’ has no initializer`, ``, "`auto` takes the type of the first value, and `$1` has none."},
	{`^narrowing conversion of ‘[^’]+’ from ‘([^’]+)’ to ‘([^’]+)’`, ``, "Between `{` and `}` nothing may get lost, and from `$1` to `$2` something can."},
	{`^use of deleted function ‘[^’(]*?(\w+)(?:<[^’(]*>)?\(const `, ``, "A `$1` cannot be copied."},
	{`^type ‘[^’]+’ argument given to ‘delete’, expected pointer`, ``, "`delete` needs a pointer that came from `new`, and this is none."},
	{`^invalid conversion from ‘void\*’ to`, ``, "Unlike C, C++ does not make another pointer out of a `void*` by itself."},
	{`^(?:cannot|could not) convert ‘[^’]+’ from ‘([^’<][^’]{0,40})’ to ‘([^’]{1,40})’`, ``, "Here belongs a value of type `$2`, and this one is of type `$1`."},
	{`^cannot convert ‘([^’]{1,40})’ to ‘([^’]{1,40})’`, ``, "Here belongs a value of type `$2`, and this one is of type `$1`."},
	{`^conversion from ‘([^’]{1,40})’ to non-scalar type ‘([^’]{1,40})’ requested`, ``, "Here belongs a value of type `$2`, and this one is of type `$1`."},
	{`^suggest parentheses around comparison in operand of ‘&’`, `^[^=]*[^&=]&\s*\w+\s*[=!]=`, "`==` comes before a single `&`. For bits, the `&` needs `(` and `)` around it. Two conditions are joined with `&&`."},
	{`^suggest parentheses around comparison in operand of ‘(&|\|)’`, ``, "A single `$1` works on bits. Two conditions are joined with `$1$1`."},
	{`^result of ‘\d+ ?\^`, ``, "`^` does not raise to a power. It works on bits."},
	{`^suggest parentheses around assignment used as truth value`, ``, "A single `=` stores a value. Write `==` to compare."},
	{`^lvalue required as left operand of assignment`, ``, "`=` stores what is on its right in the variable on its left, and there is no variable. `==` compares."},
	{`^assignment to expression with array type|^invalid array assignment`, ``, "`=` cannot fill a whole array. Its elements are copied one at a time."},
	{`^(?:assignment|increment|decrement) of read-only location`, ``, "What is meant here is `const`, so it cannot be changed."},
	{`^(?:assignment|increment|decrement) of read-only reference ‘(\w+)’`, ``, "`$1` is a `const` reference, so nothing can be changed through it."},
	{`^(?:assignment|increment|decrement) of member ‘[^’]*?(\w+)’ in read-only object`, ``, "`$1` cannot be changed here: the object or this function is `const`."},
	{`^invalid type argument of unary ‘\*’ \(have ‘([^’]+)’\)`, ``, "`*` follows a pointer, and this is of type `$1`."},
	{`^invalid operands to binary %|^invalid operands of types ‘[^’]+’ and ‘[^’]+’ to binary ‘operator%’`, ``, "`%` is the remainder of two whole numbers, and here is something else."},
	{`^comparisons like ‘X`, ``, "Two comparisons in a row do not work as on paper. Write two, with `&&` between them."},
	{`^comparison of integer expressions of different signedness`, ``, "One side can be negative and the other never is, like a size. A negative number counts as a huge one here."},
	{`^statement has no effect|^statement with no effect`, `^\*?\w[\w.\[\]]*\s*==`, "`==` only compares. A single `=` stores a value."},
	{`^statement has no effect|^statement with no effect`, ``, "This statement changes nothing, and nobody uses its value."},
	{`^excess elements in array initializer|^too many initializers for ‘[^’]*\[`, ``, "There are more values than places in the array."},
	{`^excess elements in struct initializer|^too many initializers for ‘`, ``, "There are more values than members."},
	{`^invalid digit "\d" in octal constant`, ``, "A number that begins with `0` counts in eights. Leave out the `0` in front."},
	{`^invalid suffix "\w+" on integer constant`, ``, "A number cannot go on with letters, and a name cannot begin with a digit."},
	{`^invalid types ‘[^’]+’ for array subscript|^subscripted value is neither array nor pointer`, ``, "`[ ]` takes an element out of an array, and this is not an array."},
	{`^comparison of unsigned expression in ‘[^’]+’ is always (true|false)`, ``, "An unsigned number is never negative, so this is always $1."},
	{`^comparison is always (true|false) due to limited range`, ``, "This is always $1: the type on one side can never hold the value on the other."},
	{`^(?:aggregate|variable|field) ‘[^’]+’ has (?:initializer but )?incomplete type`, `std::`, "Only the name of this type is known here, and not what is in it. Is its `#include` missing?"},
	{`^(?:aggregate|variable) ‘[^’]+’ has (?:incomplete type|initializer but incomplete)|^field ‘[^’]+’ has incomplete type|^storage size of|^invalid use of incomplete type`, ``, "Only the name of this type is known here, and not what is in it."},
	{`^passing argument (\d+) of ‘(str\w+)’ makes pointer from integer`, ``, "Value $1 for `$2` has to be a whole text, and this is a single character or a number."},
	{`^‘([\w.]+)’ (?:is|may be) used uninitialized`, ``, "`$1` is used before it gets a value."},
	{`^pointer ‘(\w+)’ used after ‘(?:void )?(free|operator delete)`, ``, "`$1` is used although its memory was given back."},
	{`called on pointer returned from a mismatched allocation function`, ``, "`malloc` goes with `free`, `new` with `delete`, and `new[]` with `delete[]`."},

	// Functions.
	{`^invalid use of non-static member function ‘[^’(]*::(\w+)\(|^cannot convert ‘[^’]*::(\w+)’ from type ‘[^’]*\(`, ``, "`$1$2` is a function. `()` behind its name calls it."},
	{`^too many arguments to function ‘(?:[^’]*?)(\w+)(?:\([^’]*)?’`, ``, "`$1` is given more values than it takes."},
	{`^too few arguments to function ‘(?:[^’]*?)(\w+)(?:\([^’]*)?’`, ``, "`$1` needs more values than it is given."},
	{`^no matching function for call to ‘(\w+)::(\w+)\(\)’`, ``, "No `$1` can be made without values: its constructor wants some."},
	{`^no matching function for call to ‘[^’(]*?(\w+)(?:<[^’(]*>)?\(`, ``, "No `$1` takes these values. Compare their number, their order and their types."},
	{`^expected (?:primary-)?expression before ‘(?:int|double|char|float|const|bool)’`, `\w\s*\((?:[^()]*,)?\s*(?:const |int |double |char |float |bool )`, "A call names only the values. Their types stand where the function is made."},
	{`^control reaches end of non-void function|^no return statement in function returning non-void`, ``, "This function promises to return a value, but it can end without a `return`."},
	{`^‘return’ with a value, in function returning void|^return-statement with a value, in function returning ‘void’`, ``, "This function is `void`: it returns nothing, and here it returns a value."},
	{`^‘return’ with no value|^return-statement with no value`, ``, "This function promises to return a value, and this `return` has none."},
	{`^void value not ignored`, ``, "This function returns nothing, so there is no value to use."},
	{`^called object ‘(\w+)’ is not a function|^‘(\w+)’ cannot be used as a function`, ``, "`$1$2` is not a function, so no `( )` can stand behind it."},
	{`^infinite recursion detected`, ``, "This function calls itself every time, so it never comes to an end."},
	{`^function returns address of local variable|^(?:address of|reference to) local variable ‘\w+’ returned`, ``, "The variable is gone when the function returns. Its address leads to nothing then."},
	{`^unterminated argument list invoking macro "(\w+)"`, ``, "The `(` behind `$1` is never closed."},
	{`^a function-definition is not allowed here|^invalid storage class for function`, ``, "A function cannot stand inside of another one. Is a `}` missing above it?"},
	{`^‘sizeof’ on array function parameter`, ``, "Inside of a function such an array is only an address, and `sizeof` gives the size of that."},
	{`^return type of ‘main’ is not ‘int’|^‘::main’ must return ‘int’`, ``, "`main` always returns an `int`."},
	{`^cannot declare ‘::main’ to be a global variable`, ``, "`main` is a function. The `( )` behind its name is missing, or not closed."},
	{`^passing ‘const ([^’]+)’ as ‘this’ argument discards qualifiers`, ``, "This object is `const`, and the function that is called does not promise to leave it as it is."},
	{`^no declaration matches ‘([^’]+)’`, ``, "The class has no function exactly like this one. Compare the name, the parameters and `const`."},
	{`^cannot declare variable ‘\w+’ to be of abstract type ‘([^’]+)’|^invalid new-expression of abstract class type ‘([^’]+)’`, ``, "`$1$2` has a virtual function that no class says anything about yet, so no object can be made."},

	// Statements.
	{`^expected (?:declaration or statement|‘}’) at end of input`, ``, "A `{` is never closed. A `}` is missing."},
	{`^expected ‘;’ before ‘{’`, `\belse\s*\(`, "`else` has no condition. With one it is `else if`."},
	{`^expected ‘;’ before ‘}’`, ``, "In front of the `}` a `;` is missing."},
	{`^expected ‘\(’ before`, `\b(?:if|while|for|switch)\b`, "The condition stands between `(` and `)`."},
	{`^expected ‘;’ before ‘\)’`, ``, "There is a `)` too many here, or a `(` is missing."},
	{`^expected ‘;’ before ‘in’`, `\bfor\b`, "Between the variable and what it goes through stands a `:`, and not `in`."},
	{`^expected ‘;’ before (?:string|numeric) constant`, `\bcout\b`, "Between two things to print stands `<<`, and here is none."},
	{`^expected ‘;’ before ‘(\w+)’`, `\bcout\b`, "Something is missing in front of `$1`. Between two things to print stands `<<`."},
	{`^expected ‘:’ (?:or ‘...’ )?before`, `\bcase\b|\bdefault\b`, "Behind a `case` and its value stands a `:`."},
	{`^expected ‘:’ before`, `\b(?:public|private|protected)\b`, "Behind `public`, `private` and `protected` stands a `:`."},
	{`^jump to case label`, ``, "An earlier `case` makes a variable. It needs `{` and `}` around what it does."},
	{`^‘else’ without a previous ‘if’`, ``, "This `else` has no `if`. Is there a `;` right behind the condition, or are `{` and `}` missing?"},
	{`^this statement may fall through`, ``, "This `case` has no `break` at its end, so the program goes on into the next one."},
	{`^duplicate case value`, ``, "Two `case` have the same value."},
	{`^pointers are not permitted as case values`, ``, "`case` works with whole numbers and single characters, and not with texts."},
	{`^switch quantity not an integer`, ``, "`switch` works with whole numbers and single characters, and this is something else."},
	{`^multiple default labels`, ``, "A `switch` can have only one `default`."},
	{`^break statement not within loop or switch`, ``, "`break` ends a loop or a `switch`, and there is none around it."},
	{`^(continue) statement not within`, ``, "There is no loop around this `$1`."},
	{`^suggest braces around empty body in an ‘(\w+)’`, ``, "The `$1` ends at the `;` right behind it. What comes next runs in any case."},
	{`^this ‘(\w+)’ clause does not guard`, `;$`, "The `;` at the end of this line is all that the `$1` does. What stands below is not part of it."},
	{`^this ‘(\w+)’ clause does not guard`, `[^;]$`, "Only the first statement after the `$1` belongs to it. `{` and `}` hold several together."},
	{`^expected (?:identifier or ‘\(’|unqualified-id) before ‘(return|if|for|while|switch|else|do)’`, ``, "This `$1` stands outside of every function. Is there a `}` too many above it, or a `{` missing?"},

	// Lines with a #.
	{`^extra tokens at end of #include`, `;$`, "There is no `;` behind an `#include`."},
	{`^unterminated (?:conditional directive|#(ifndef|ifdef|if|else))`, ``, "This `#$1` has no `#endif`."},

	// The least pressing ones are last.
	{`^unused variable ‘(\w+)’`, ``, "`$1` is made here and never used."},
	{`^variable ‘(\w+)’ set but not used`, ``, "`$1` gets a value here, and nothing ever looks at it."},
	{`^unused parameter ‘(\w+)’`, ``, "The function never uses its parameter `$1`."},
}

// patterns are the expressions of sentences, compiled once.
var patterns = func() (all []struct{ message, line *regexp.Regexp }) {
	for _, s := range sentences {
		all = append(all, struct{ message, line *regexp.Regexp }{regexp.MustCompile(s.message), regexp.MustCompile(s.line)})
	}

	return all
}()

var (
	missingEnd   = regexp.MustCompile(`^expected (?:‘,’ or )?‘;’ (?:before|at end)`)
	missingAfter = regexp.MustCompile(`^expected (?:‘;’, identifier or ‘\(’ before|‘;’ after \w+ definition)`)
	// missingBelow comes for the function or the declaration after one without its end.
	missingBelow = regexp.MustCompile(`^expected (?:‘=’, ‘,’, ‘;’, ‘asm’ or ‘__attribute__’|‘:’, ‘,’, ‘;’, ‘}’ or ‘__attribute__’|initializer) before`)
	onlyNamed    = regexp.MustCompile(`^[\w:<>, *&]+[\s*&]+[\w\[\]]+$`) // a variable without a value
	notNamed     = regexp.MustCompile(`^(?:struct|class|enum|union|namespace) \w+$|^(?:if|for|while|switch|else|return)\b`)
	missingBrace = regexp.MustCompile(`^expected (?:declaration specifiers|initializer) before|^parameter ‘\w+’ is initialized|^named return values are no longer`)
	typeEnd      = regexp.MustCompile(`a semicolon (?:is|may be) missing after the definition of ‘(\w+)’`)
	oldStyle     = regexp.MustCompile(`^old-style parameter declarations`)
	strayBrace   = regexp.MustCompile(`^expected (?:identifier or ‘\(’|declaration) before ‘}’ token`)
	headerNote   = regexp.MustCompile(`(?:is defined in header|^include) ‘(<[^’]+>)’`)
	stdNote      = regexp.MustCompile(`^  ‘std::(\w+)’`)
	usedBefore   = regexp.MustCompile(`^previous implicit declaration of ‘(\w+)’`)
	argumentNote = regexp.MustCompile(`^expected ‘([^’]+)’(?: \{aka ‘[^’]*’\})? but argument is of type ‘([^’]+)’`)
	wrongValue   = regexp.MustCompile(`^(?:incompatible type for argument|passing argument) (\d+) of ‘(\w+)’`)
	unknownName  = regexp.MustCompile(`^(?:‘(\w+)’ (?:undeclared|was not declared|has not been declared|does not name a type|is not a member of ‘std’)|implicit declaration of function ‘(\w+)’|unknown type name ‘(\w+)’)`)
	noSuchFile   = regexp.MustCompile(`^([\w./+-]+): No such file or directory`)
	twice        = regexp.MustCompile(`^(?:redefinition of|redeclaration of|conflicting types for|conflicting declaration) ‘(?:[^’(]*[ *&])?((?:struct |class |enum )?\w+)(\(.*)?’`)
	readOnly     = regexp.MustCompile(`^(?:assignment|increment|decrement) of read-only variable ‘(\w+)’`)
	memberEnd    = regexp.MustCompile(`^(?:\w|~|\}|\[\[)`) // what can follow the end of a member
	statements   = regexp.MustCompile(`^\s*(?:for|if|while|switch|do|return)\b`)
	forLoop      = regexp.MustCompile(`\bfor\b`)
	missingParen = regexp.MustCompile(`^expected (?:‘\)’|‘,’ or ‘\)’)(?: before ‘(\w+)’)?`)
	idle         = regexp.MustCompile(`^unused |set but not used|defined but not used`)
	otherNames   = regexp.MustCompile(` \{aka ‘[^’]*’\}`)
	quotes       = regexp.MustCompile(`"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|//[^\n]*|/\*[\s\S]*?\*/`)
	moreMacro    = regexp.MustCompile(`(?m)^[ \t]*#(?:.*\\\n)+.*$`)
	notSpace     = regexp.MustCompile(`[^\n]`)
	onlyCpp      = regexp.MustCompile(`^(?:std|cout|cin|cerr|endl|vector|string|nullptr|new|delete|class|namespace|using|template)$`)
	cppHeaders   = regexp.MustCompile(`^(?:iostream|string|vector|array|map|set|unordered_map|algorithm|memory|fstream|sstream|iomanip|utility|functional|optional|variant|span|string_view|thread|mutex|atomic|stdexcept|c(?:stdio|stdlib|string|math|assert|stdint|ctype|limits|stddef|time))$`)
	cHeaders     = regexp.MustCompile(`^(?:stdio|stdlib|math|assert|stdint|stdbool|ctype|limits|time|errno|unistd|pthread|signal)$`)
)

// homes are the headers of names for which the compiler does not know them.
var homes = map[string]string{
	"sort": "algorithm", "stable_sort": "algorithm", "find": "algorithm", "find_if": "algorithm", "count": "algorithm", "count_if": "algorithm", "reverse": "algorithm", "min": "algorithm", "max": "algorithm",
	"max_element": "algorithm", "min_element": "algorithm", "lower_bound": "algorithm", "binary_search": "algorithm", "transform": "algorithm", "all_of": "algorithm", "any_of": "algorithm",
	"format": "format", "accumulate": "numeric", "iota": "numeric", "setw": "iomanip", "setprecision": "iomanip", "setfill": "iomanip",
	"cout": "iostream", "cin": "iostream", "cerr": "iostream", "endl": "iostream", "string": "string", "vector": "vector", // clang does not know these either
	"strlen": "cstring", "strcmp": "cstring", "memcpy": "cstring", "sqrt": "cmath", "pow": "cmath",
}

// homesInC are the same for C.
var homesInC = map[string]string{
	"bool": "stdbool.h", "uint8_t": "stdint.h", "int32_t": "stdint.h", "uint32_t": "stdint.h", "int64_t": "stdint.h", "uint64_t": "stdint.h",
	"pthread_t": "pthread.h", "pthread_mutex_t": "pthread.h", "pthread_cond_t": "pthread.h", "pthread_create": "pthread.h", "pthread_join": "pthread.h",
	"fork": "unistd.h", "pipe": "unistd.h", "read": "unistd.h", "write": "unistd.h", "close": "unistd.h", "dup2": "unistd.h", "execvp": "unistd.h", "usleep": "unistd.h",
	"wait": "sys/wait.h", "waitpid": "sys/wait.h", "WIFEXITED": "sys/wait.h", "WEXITSTATUS": "sys/wait.h", "socket": "sys/socket.h", "AF_UNIX": "sys/socket.h", "AF_INET": "sys/socket.h",
}

// library are names that C++ learners write without std::, where GCC knows no better.
var library = regexp.MustCompile(`^(?:cout|cin|cerr|endl|nullopt|unique_ptr|shared_ptr|make_unique|make_shared|string_view|ostringstream|istringstream|lock_guard|jthread|ostream|istream|ifstream|ofstream)$`)

// standard says whether a name in a line is the library's: a learner's own count or array that does not exist has a namesake there.
func standard(name, line string) bool {
	return library.MatchString(name) ||
		regexp.MustCompile(`(?:^|[^\w:.>])(?:`+name+`\s*<|string\s*[>,)(]|(?:string|mutex|thread|ifstream|ofstream|ostringstream|istringstream|stringstream|string_view)[&*]*\s+[&*]*\w)`).MatchString(line) ||
		regexp.MustCompile(`(?:^|[^\w:.>])(?:max|min|swap|sort|copy|move|to_string|getline|make_unique|make_shared|stoi|stod|find|reverse|accumulate)\s*\(`).MatchString(line)
}

// inPlainWords is what the first error means, or the first warning with a meaning, empty when it is not surely known. It also moves
// the marks of messages that name the place after the mistake.
func (b *Built) inPlainWords() (string, Diagnostic) {
	if isClang {
		return b.clangInPlainWords()
	}
	first := -1
	for i := range b.Diagnostics {
		d := &b.Diagnostics[i]
		b.mark(d)
		if d.Severity == "error" && first < 0 {
			first = i
		}
	}
	if first >= 0 {
		return b.sentence(first), b.Diagnostics[first]
	}
	if !b.OK {
		for i, d := range b.Diagnostics { // a misspelled function is only a warning, and then the linker does not find it
			if m := unknownName.FindStringSubmatch(d.Message); m != nil && m[2] != "" && strings.Contains(b.Log, "`"+m[2]+"'") {
				return b.sentence(i), d
			}
		}

		return b.linking(), Diagnostic{}
	}
	for _, unused := range []bool{false, true} {
		for i, d := range b.Diagnostics {
			if d.Severity != "warning" || idle.MatchString(d.Message) != unused {
				continue
			}
			if says := b.sentence(i); says != "" {
				return says, d
			}
		}
	}

	return "", Diagnostic{}
}

// mark finds the line without its semicolon, which can be the last one of a header above.
func (b *Built) mark(d *Diagnostic) {
	never := ""
	file, line, column := d.File, d.Line, d.Column
	switch {
	case strings.HasPrefix(d.Message, "expected ‘,’ or ‘;’"): // the end of a variable, whose values can be between braces
		never = ";{,("
	case strings.HasSuffix(d.Message, "at end of member declaration"):
		if below := b.below(file, line); b.deeper(file, line, file, below) || !memberEnd.MatchString(b.code(file, below)) {
			return // it is a function without its {, or goes on
		}
		never, column = ";{,(", len(b.files[file])+1 // the message names the name, and the value can come after that
	case missingEnd.MatchString(d.Message):
		never = ";{},("
	case missingAfter.MatchString(d.Message): // the end of a type, which is a brace
		if b.lacksBrace(file) {
			return // it ends too early
		}
		never = ";{,("
		if lines := strings.Split(b.bare(file), "\n"); b.isC(file) && line <= len(lines) && !strings.ContainsAny(lines[line-1][:min(max(column-1, 0), len(lines[line-1]))], ";{}") {
			column = 1 // the message can name the second word of what comes next
		}
	case missingBelow.MatchString(d.Message):
		if strings.HasPrefix(b.code(file, line), "{") { // the function's name is above
			file, line = b.above(file, line)
		}
		above, at := b.above(file, line)
		code := b.code(above, at)
		if b.deeper(above, at, file, line) || !strings.HasSuffix(code, ")") && !onlyNamed.MatchString(code) || notNamed.MatchString(code) {
			return // what is missing may be the { behind it
		}
		never, column = ";{},(", 1
	case oldStyle.MatchString(d.Message) && strings.HasSuffix(b.code(file, line), ")"):
		line, column, never = line+1, 1, ";{},("
	default:
		return
	}
	file, line, column = b.lacksEnd(file, line, column, never)
	if file == d.File {
		d.MarkLine, d.MarkColumn = line, column
	} else if line > 0 {
		d.File, d.Line, d.Column, d.MarkLine, d.MarkColumn = file, line, column, line, column
	}
}

// sentence is what one message means, with the help of its notes, which come right after it.
func (b *Built) sentence(at int) string {
	d := b.Diagnostics[at]
	line := b.code(d.File, d.Line)
	if !slices.Contains(b.sources(), d.File) { // what make and cmake say about their own files
		return b.linking()
	}
	if d.MarkLine > 0 {
		return b.line(d.File, d.MarkLine) + " has no `;` at its end."
	}
	for _, other := range b.Diagnostics[at+1:] { // the same mistake, and only this message names its line
		if missingBelow.MatchString(d.Message) && oldStyle.MatchString(other.Message) && other.MarkLine > 0 {
			return b.line(other.File, other.MarkLine) + " has no `;` at its end."
		}
	}
	if file, above := b.above(d.File, d.Line); missingBrace.MatchString(d.Message) && above > 0 && strings.HasSuffix(b.code(file, above), ")") && b.deeper(file, above, d.File, d.Line) {
		return "Behind line " + strconv.Itoa(above) + " the `{` is missing with which a function begins."
	}
	// The message also comes for "int }", and then the brace is not what is wrong.
	if strayBrace.MatchString(d.Message) {
		if file, above := b.above(d.File, d.Line); line == "}" && file == d.File && strings.HasSuffix(b.code(file, above), "}") {
			return "The `}` on line " + strconv.Itoa(d.Line) + " closes nothing: every `{` above it is closed already."
		}

		return ""
	}
	if missingEnd.MatchString(d.Message) && strings.HasPrefix(line, "using ") {
		return ""
	}
	if m := noSuchFile.FindStringSubmatch(d.Message); m != nil {
		return b.noHeader(d.File, line, m[1])
	}
	for _, note := range b.Diagnostics[at+1:] {
		if note.Severity != "note" {
			break
		}
		if m := usedBefore.FindStringSubmatch(note.Message); m != nil {
			return "Line " + strconv.Itoa(note.Line) + " uses `" + m[1] + "`, but it is only made further down. Move it, or a declaration of it, above."
		}
		if m := headerNote.FindStringSubmatch(note.Message); m != nil && !b.includes(d.File, m[1]) {
			return "This comes from `" + m[1] + "`. Write `#include " + m[1] + "` at the top."
		}
		if m := typeEnd.FindStringSubmatch(note.Message); m != nil {
			return "Behind the `}` of `" + m[1] + "` a `;` is missing."
		}
		if m, name := stdNote.FindStringSubmatch(note.Message), unknownName.FindStringSubmatch(d.Message); m != nil && name != nil && name[1] == m[1] && standard(m[1], line) {
			return "`" + m[1] + "` belongs to the standard library. Write `std::" + m[1] + "`."
		}
		if m, what := argumentNote.FindStringSubmatch(note.Message), wrongValue.FindStringSubmatch(d.Message); m != nil && what != nil && len(m[1])+len(m[2]) < 60 {
			if strings.HasPrefix(m[1], "const char *") && !b.has(note.File) || strings.Contains(d.Message, "discards") {
				break // their own sentences are better
			}
			m[1] = strings.TrimSuffix(m[1], " restrict")
			if m[1] == m[2]+" *" {
				return "Value " + what[1] + " for `" + what[2] + "` has to be the address of the `" + m[2] + "`, and not the `" + m[2] + "` itself."
			}

			return "Value " + what[1] + " for `" + what[2] + "` has to be of type `" + m[1] + "`, and it is of type `" + m[2] + "`."
		}
		if m := twice.FindStringSubmatch(d.Message); m != nil {
			return b.again(d, note, m[1], m[2] != "")
		}
	}
	for _, other := range b.Diagnostics { // what follows such a word can get the error
		if m := unknownName.FindStringSubmatch(other.Message); m != nil && other.File == d.File && other.Line == d.Line {
			if word := misspelled(m[1] + m[2] + m[3]); word != "" {
				return "There is no `" + m[1] + m[2] + m[3] + "`. Did you mean `" + word + "`?"
			}
		}
	}
	if m := unknownName.FindStringSubmatch(d.Message); m != nil && m[3] != "" {
		if b.isC(d.File) && m[3] != "string" && onlyCpp.MatchString(m[3]) {
			return "`" + m[3] + "` belongs to C++, and this is C."
		}
		if says := b.fromC(m[3]); says != "" {
			return says
		}
	} else if m != nil {
		if says := b.unknown(d, m[1]+m[2]); says != "" {
			return says
		}
	}
	if m := readOnly.FindStringSubmatch(d.Message); m != nil {
		if regexp.MustCompile(`\bconst(?:expr)?\b[^;()]*\b` + m[1] + `\b`).MatchString(b.bare(d.File)) {
			return "`" + m[1] + "` is `const`, so it keeps the value it began with."
		}
		if strings.Contains(b.bare(d.File), "[") && !b.isC(d.File) {
			return "`" + m[1] + "` cannot be changed here. A lambda keeps its copies of variables as they were."
		}

		return ""
	}
	if strings.HasPrefix(d.Message, "expected ") && b.opens(d) {
		return "A `(` on line " + strconv.Itoa(d.Line) + " is never closed. A `)` is missing."
	}
	if strings.HasPrefix(d.Message, "expected ‘;’ before ‘}’") && b.lacksBrace(d.File) {
		return ""
	}
	if missingParen.MatchString(d.Message) {
		if b.isC(d.File) && regexp.MustCompile(`before ‘(?:and|or|not)’`).MatchString(d.Message) {
			return "C writes `&&` for and, `||` for or, and `!` for not."
		}
		if m := missingParen.FindStringSubmatch(d.Message); m[1] != "" {
			if before := regexp.MustCompile(`((?:std::)?[A-Za-z_]\w*)[\s&*]+` + m[1] + `\b`).FindStringSubmatch(line); before != nil {
				if !b.isC(d.File) && before[1] == "string" {
					return "`string` belongs to the standard library. Write `std::string`."
				}

				return "" // the word in front can be a type that is not known
			}
			return "Something is missing in front of `" + m[1] + "`, such as a `,` or a sign like `+`."
		}

		return ""
	}
	if says := b.macro(d, line); says != "" {
		return says
	}
	message := b.tidyTypes(d.Message)
	for i, s := range sentences {
		if m := patterns[i].message.FindStringSubmatchIndex(message); m != nil && patterns[i].line.MatchString(line) {
			return string(patterns[i].message.ExpandString(nil, strings.NewReplacer("$1$2", "${1}${2}", "$2$3", "${2}${3}").Replace(s.plain), message, m))
		}
	}

	return ""
}

// tidyTypes leaves one name for each type, the one that the learner writes.
func (b *Built) tidyTypes(message string) string {
	return strings.NewReplacer(
		"std::__cxx11::basic_string<char>", "std::string", "std::basic_istream<char>::__istream_type", "std::istream", "std::basic_istream<char>", "std::istream",
		"std::basic_ostream<char>::__ostream_type", "std::ostream", "std::basic_ostream<char>", "std::ostream",
	).Replace(otherNames.ReplaceAllString(message, ""))
}

// noHeader says why an #include finds nothing.
func (b *Built) noHeader(file, line, name string) string {
	if b.isC(file) && cppHeaders.MatchString(name) {
		return "`<" + name + ">` belongs to C++, and this is C."
	}
	if cHeaders.MatchString(name) || name == "string" {
		return "The name of this header ends in `.h`: `<" + name + ".h>`."
	}
	switch own := b.find(file, name); {
	case own == "":
		return "There is no file called `" + name + "` to include. Check the spelling."
	case strings.Contains(line, "<") && own == filepath.Join(filepath.Dir(file), name):
		return "`" + name + "` is your own file. Its name stands between `\"` and `\"`, and not between `<` and `>`."
	default:
		return "The file is there, in `" + strings.TrimSuffix(strings.TrimSuffix(own, name), "/") + "`, but the compiler does not know that it has to look there."
	}
}

// unknown says where a name is that the compiler does not know in this place, as far as the files show it.
func (b *Built) unknown(d Diagnostic, name string) string {
	if b.isC(d.File) && onlyCpp.MatchString(name) {
		if name == "string" {
			return ""
		}

		return "`" + name + "` belongs to C++, and this is C."
	}
	if says := b.fromC(name); says != "" {
		return says
	}
	if home := homes[name]; home != "" && strings.Contains(d.Message, "‘std’") && !b.includes(d.File, "<"+home+">") {
		return "`std::" + name + "` comes from `<" + home + ">`. Write `#include <" + home + ">` at the top."
	}
	if strings.Contains(d.Message, "‘std’") {
		return ""
	}
	if line := b.code(d.File, d.Line); !b.isC(d.File) && (library.MatchString(name) || (regexp.MustCompile(`did you mean ‘std::(?:\w+::)?`+name+`’`).MatchString(d.Message) || strings.Contains(b.all(), "<"+name+">") || name == "string" && strings.Contains(b.all(), "<iostream>")) && standard(name, line)) {
		return "`" + name + "` belongs to the standard library. Write `std::" + name + "`."
	}
	if strings.Contains(d.Message, "does not name a type") {
		return "" // a misspelled type, or a statement outside of every function
	}
	if at, ok := b.defined(name); ok && at.variable == false {
		if at.file == d.File && at.line > d.Line {
			return b.line(d.File, d.Line) + " uses `" + name + "`, but it is only made further down. Move it, or a declaration of it, above."
		}
		if at.file != d.File && !strings.Contains(at.before, "static") {
			return "`" + name + "` is in `" + at.file + "`, but `" + d.File + "` does not know it: no declaration of it stands above this line."
		}
	}
	made := regexp.MustCompile(`[\w>*&]\s+[*&]*` + name + `\s*(?:[=;,\[{):]|$)`)
	for line := 1; line < d.Line; line++ {
		if code := b.code(d.File, line); made.MatchString(code) && !strings.HasPrefix(code, "return") {
			if strings.Contains(d.Message, "(not in a function)") {
				return "This line stands outside of every function. Is there a `}` too many above it, or a `{` missing?"
			}

			return "There is no `" + name + "` in this place. What is made between `{` and `}` is gone behind the `}`."
		}
	}

	return ""
}

// misspelled is the word of the language with the same letters in another order.
func misspelled(name string) string {
	letters := func(word string) string { return string(slices.Sorted(slices.Values([]byte(word)))) }
	for _, word := range []string{"return", "while", "for", "if", "else", "switch", "case", "break", "continue", "int", "double", "char", "float", "void", "bool", "const", "struct", "printf", "scanf"} {
		if word != name && letters(word) == letters(name) {
			return word
		}
	}

	return ""
}

// fromC is for a name that is in a header of C which is not included.
func (b *Built) fromC(name string) string {
	home := homesInC[name]
	if _, own := b.defined(name); home == "" || own || strings.Contains(b.all(), "<"+home+">") {
		return ""
	}

	return "`" + name + "` comes from `<" + home + ">`. Write `#include <" + home + ">` at the top."
}

// again is for a name that is made a second time.
func (b *Built) again(d, before Diagnostic, name string, function bool) string {
	switch {
	case !b.has(before.File):
		return "The standard library has a `" + name + "` already. Yours needs another name."
	case before.File == d.File && before.Line == d.Line && strings.HasPrefix(filepath.Ext(d.File), ".h"):
		return "`" + d.File + "` is included twice, so `" + name + "` is made twice. A header needs a guard against that."
	case strings.HasPrefix(d.Message, "conflicting"):
		return "`" + name + "` is also made on " + strings.ToLower(b.line(before.File, before.Line)[:1]) + b.line(before.File, before.Line)[1:] + ", and the two do not go together."
	// GCC names a C function without brackets, and shows them in the note's type: ‘int(int, int)’.
	case function || strings.Contains(name, " ") || strings.Contains(before.Message, "(") && !strings.Contains(before.Message, "(*"):
		return "`" + name + "` is made twice. The first is on " + strings.ToLower(b.line(before.File, before.Line)[:1]) + b.line(before.File, before.Line)[1:] + "."
	}

	return "`" + name + "` exists already. A type in front makes a new variable, and without it the old one gets a new value."
}

var define = regexp.MustCompile(`^#\s*define\s+(\w+)\s*(=.*|.*;)$`)

// opens says whether the statement around a mistake has more ( than ). It can go on below the line.
func (b *Built) opens(d Diagnostic) bool {
	lines := strings.Split(b.bare(d.File), "\n")
	if d.Line < 1 || d.Line > len(lines) {
		return false
	}
	units := utf16.Encode([]rune(lines[d.Line-1]))
	at := min(max(d.Column-1, 0), len(units))
	before, statement := text(string(utf16.Decode(units[:at]))), text(string(utf16.Decode(units[at:])))
	ends := ";{}"
	if loops := forLoop.FindAllStringIndex(before+statement, -1); loops != nil { // which has a ; between its ( )
		ends = "{}"
		before, statement = "", (before + statement)[loops[len(loops)-1][0]:]
	} else {
		before = before[strings.LastIndexAny(before, ends)+1:]
	}
	for line := d.Line; line < len(lines) && !strings.ContainsAny(statement, ";{}") && !statements.MatchString(lines[line]); line++ {
		statement += " " + text(lines[line])
	}
	if end := strings.IndexAny(statement, ends); end >= 0 {
		statement = statement[:end]
	}

	return strings.Count(before+statement, "(") > strings.Count(before+statement, ")")
}

// macro finds a #define with a character too much, for which every line that uses it gets the blame.
func (b *Built) macro(d Diagnostic, line string) string {
	if !strings.HasPrefix(d.Message, "expected ") {
		return ""
	}
	for number := 1; number < d.Line; number++ {
		if m := define.FindStringSubmatch(b.code(d.File, number)); m != nil && regexp.MustCompile(`\b`+m[1]+`\b`).MatchString(line) {
			sign := m[2][:1]
			if sign != "=" {
				sign = ";"
			}

			return "Line " + strconv.Itoa(number) + " puts a `" + sign + "` into `" + m[1] + "`, and so it stands here too. A `#define` is no statement."
		}
	}

	return ""
}

// isC says whether a file is C and not C++. A header is what the files beside it are.
func (b *Built) isC(file string) bool {
	if filepath.Ext(file) != ".h" {
		return filepath.Ext(file) == ".c"
	}
	for other := range b.files {
		if ext := filepath.Ext(other); ext == ".cpp" || ext == ".hpp" {
			return false
		}
	}

	return true
}

// line is the beginning of a sentence. With several files it names the one.
func (b *Built) line(file string, line int) string {
	says := "Line " + strconv.Itoa(line)
	if len(b.files) > 1 {
		says += " of `" + file + "`"
	}

	return says
}

// includes says whether a file has an #include of this, such as <stdio.h>.
func (b *Built) includes(file, header string) bool {
	return regexp.MustCompile(`(?m)^\s*#\s*include\s*` + regexp.QuoteMeta(header)).MatchString(b.bare(file))
}

// find is the learner's file that an #include in from means, empty when there is none of that name.
func (b *Built) find(from, name string) string {
	if near := filepath.Join(filepath.Dir(from), name); b.has(near) {
		return near
	}
	for file := range b.files {
		if strings.HasSuffix("/"+file, "/"+strings.TrimPrefix(filepath.Clean(name), "../")) {
			return file
		}
	}

	return ""
}

// bare is a file with spaces in place of its comments, so that every line and column stays the same.
func (b *Built) bare(file string) string {
	if text, done := b.bared[file]; done {
		return text
	}
	b.bared[file] = quotes.ReplaceAllStringFunc(b.files[file], func(s string) string {
		if s[0] != '/' {
			return s
		}

		return strings.Map(func(r rune) rune {
			if r == '\n' {
				return r
			}

			return ' '
		}, s)
	})
	// A macro can go on below its line, and is no code of its own there.
	b.bared[file] = moreMacro.ReplaceAllStringFunc(b.bared[file], func(macro string) string {
		first, rest, _ := strings.Cut(macro, "\n")

		return first + "\n" + notSpace.ReplaceAllString(rest, " ")
	})

	return b.bared[file]
}

// text is a line without what stands between quotes.
func text(line string) string { return quotes.ReplaceAllString(line, "") }

// code is one line without comments and the space around it.
func (b *Built) code(file string, line int) string {
	lines := strings.Split(b.bare(file), "\n")
	if line < 1 || line > len(lines) {
		return ""
	}

	return strings.Trim(lines[line-1], " \t\r\n") // other spaces are mistakes, which a sentence is about
}

// lacksBrace says whether a file closes more than it opens. What looks like an end may be none then.
func (b *Built) lacksBrace(file string) bool {
	all := text(b.bare(file))

	return strings.Count(all, "{") < strings.Count(all, "}")
}

// below is the next line with code.
func (b *Built) below(file string, line int) int {
	for line++; line <= strings.Count(b.bare(file), "\n") && b.code(file, line) == ""; line++ {
	}

	return line
}

// deeper says whether a line stands further to the right than one above it, as what belongs to a function does.
func (b *Built) deeper(above string, at int, file string, line int) bool {
	lines := strings.Split(b.bare(file), "\n")
	if above != file || at < 1 || line > len(lines) || b.code(file, line) == "}" {
		return false
	}
	indent := func(line int) int { return len(lines[line-1]) - len(strings.TrimLeft(lines[line-1], " \t")) }

	return indent(line) > indent(at)
}

var ownInclude = regexp.MustCompile(`^#\s*include\s*"([^"]+)"`)

// above is the last line with code before this one, which can be in a header that is included there. The line is 0 when there is none.
func (b *Built) above(file string, line int) (string, int) { return b.aboveIn(file, line, 8) }

func (b *Built) aboveIn(file string, line, deep int) (string, int) {
	for line--; line > 0 && deep > 0; line-- {
		code := b.code(file, line)
		if m := ownInclude.FindStringSubmatch(code); m != nil {
			if header := b.find(file, m[1]); header != "" {
				if from, at := b.aboveIn(header, strings.Count(b.files[header], "\n")+2, deep-1); at > 0 {
					return from, at
				}
			}
		} else if code != "" && code[0] != '#' {
			return file, line
		}
	}

	return file, 0
}

// lacksEnd is the end of the line without its semicolon, line 0 when the semicolon may be missing in the middle of a line. GCC names
// that end, or the next word, which can be on a later line. No semicolon is missing behind one of the characters in never.
func (b *Built) lacksEnd(file string, line, column int, never string) (string, int, int) {
	lines := strings.Split(b.bare(file), "\n")
	if line < 1 || line > len(lines)+1 {
		return file, 0, 0
	}
	units := []uint16{}
	if line <= len(lines) {
		units = utf16.Encode([]rune(lines[line-1]))
	}
	at := min(max(column-1, 0), len(units))
	if strings.TrimSpace(string(utf16.Decode(units[:at]))) == "" { // the next word is the first of its line
		if file, line = b.above(file, line); line == 0 {
			return file, 0, 0
		}
	} else if strings.TrimSpace(string(utf16.Decode(units[at:]))) != "" {
		return file, 0, 0
	}
	code := b.code(file, line)
	if code == "" || code[0] == '#' || strings.ContainsAny(code[len(code)-1:], never) {
		return file, 0, 0
	}
	end := strings.TrimRight(strings.Split(b.bare(file), "\n")[line-1], " \t\r")

	return file, line, len(utf16.Encode([]rune(end))) + 1
}
