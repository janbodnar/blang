main() {
auto c,i; c = 0;
   i = 36;
   while ((i = i-9) >= 0) c = c | getchar()<<i;
putchar(c);
}
