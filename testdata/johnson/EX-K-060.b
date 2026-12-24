main() {
auto c; loop:
       switch (c=getchar()){

        pr:
              case 'p':  /* print */
              case 'P':
                print();
                goto loop;

              case 's':  /* subs */
              case 'S':
                subs() ;
                goto pr;

              case 'd':  /* delete */
              case 'D':
                delete();
                goto loop;

              case '*n': /* quit on newline */
                break;

              default:
                error();  /* error if fall out */
                goto loop;

        }
}
print() putchar('P'); subs() putchar('S'); delete() putchar('D'); error() putchar('E');
