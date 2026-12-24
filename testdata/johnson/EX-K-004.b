main( ) {
  auto a, b, c, sum;

  a = 1; b = 2; c = 3;
  sum = a+b+c;
  putnumb(sum);
}
putnumb(n) {
     auto a;
     if(a=n/10)   /* assignment, not equality test */
        putnumb(a);  /* recursive */
        putchar(n%10 + '0');
    }
