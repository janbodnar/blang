/* The following function will print a non-negative number, n, to
  the base b, where 2<=b<=10,  This routine uses the fact that
  in the ANSCII character set, the digits O to 9 have sequential
  code values.  */

printn(n,b) {
	extrn putchar;
	auto a;

	if(a=n/b) /* assignment, not test for equality */
		printn(a, b); /* recursive */
	putchar(n%b + '0');
}
main() {
    extrn printn,putchar; printn(0,2); putchar(' '); printn(7,2); putchar(' '); printn(15,8); putchar(' '); printn(27,10);
}
