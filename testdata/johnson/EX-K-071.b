putnumb(n) {
     auto a;
     if(a=n/10)   /* assignment, not equality test */
        putnumb(a);  /* recursive */
        putchar(n%10 + '0');
    }
main() {
putnumb(0); putchar(' '); putnumb(589);
}
