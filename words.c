//go:build ignore

// Build the 8020 word buckets locally from the packaged, read-only English database.
// The installer checks the database and result against fixed SHA-256 values.
typedef unsigned long size_t;
typedef struct sqlite3 sqlite3;
typedef struct sqlite3_stmt Stmt;
extern int sqlite3_open_v2(const char*,sqlite3**,int,const char*);
extern int sqlite3_prepare_v2(sqlite3*,const char*,int,Stmt**,const char**);
extern int sqlite3_step(Stmt*),sqlite3_finalize(Stmt*),sqlite3_close(sqlite3*);
extern const unsigned char *sqlite3_column_text(Stmt*,int);
extern int sqlite3_column_int(Stmt*,int);
extern void qsort(void*,size_t,size_t,int(*)(const void*,const void*));
extern int strcmp(const char*,const char*),printf(const char*,...),putchar(int);
extern size_t strlen(const char*);
extern void *memcpy(void*,const void*,size_t);
extern void exit(int);
typedef struct { char w[20]; int score, keep; } Word;
static Word words[180000];
static int ids[524288], n;
static int *slot(const char *s) {
    unsigned h=0;
    for(const char *p=s;*p;p++) h=31*h+*p;
    h &= 524287;
    while(ids[h] && strcmp(s,words[ids[h]].w))h=(h+1)&524287;
    return ids+h;
}
static void add(const char *w,int score,int custom) {
    int len=strlen(w);
    if(len<3 || len>18)return;
    for(int i=0;i<len;i++)if(w[i]<'a'||w[i]>'z')return;
    int *s=slot(w);
    if(!*s){
        if(++n>=180000)exit(3);
        *s=n;memcpy(words[n].w,w,len+1);
    }
    Word *x=words+*s;
    if(x->score<score)x->score=score;
    if(custom||score>=65)x->keep=1;
}
static void protect(const char *w) {
    if(strlen(w)<5)return;
    int idx=*slot(w);
    if(idx)words[idx].keep=1;
}
static void neighbors(const char *w){
    char v[21];int k=strlen(w);
    for(int i=0;i<=k;i++){
        memcpy(v,w,k+1);
        if(i+1<k){ v[i]=w[i+1];v[i+1]=w[i];protect(v); }
        if(i<k){
            memcpy(v+i,w+i+1,k-i);protect(v);
            memcpy(v+i,w+i,k-i+1);
            for(char c='a';c<='z';c++){v[i]=c;protect(v);}
        }
        memcpy(v+i+1,w+i,k-i+1);
        for(char c='a';c<='z';c++){v[i]=c;protect(v);}
    }
}
static int compare(const void *a,const void *b){
    const Word *x=a,*y=b;
    int d=x->w[0]-y->w[0];
    if(!d)d=x->w[1]-y->w[1];
    if(!d)d=y->score-x->score;
    return d?d:strcmp(x->w,y->w);
}
static int run(void) {
    sqlite3 *db=0;Stmt *st=0;int rc;
    if(sqlite3_open_v2("/usr/share/keypad/en.sqlite",&db,1,0))return 1;
    if(sqlite3_prepare_v2(db,"SELECT word,frequency FROM words",-1,&st,0))return 2;
    while((rc=sqlite3_step(st))==100){
        const char *v=(const char*)sqlite3_column_text(st,0);
        if(v)add(v,sqlite3_column_int(st,1),0);
    }
    sqlite3_finalize(st);sqlite3_close(db);
    if(rc!=101)return 4;
    for(int i=1;i<=n;i++)if(words[i].score>=95)neighbors(words[i].w);
    #include "extra.h"
    int m=0;
    for(int i=1;i<=n;i++)if(words[i].keep){
        words[++m]=words[i];if(words[m].score<65)words[m].score=55;
    }
    if(m!=50816)return 5;
    qsort(words+1,m,sizeof(Word),compare);
    int p=1;putchar('[');
    for(int b=0;b<676;b++){
        if(b)putchar(',');
        putchar('"');
        while(p<=m && (words[p].w[0]-97)*26+words[p].w[1]-97==b){
            int rank=(words[p].score-55)/5;
            printf("%c %s ",65+(rank<25?rank:25),words[p].w+2);p++;
        }
        putchar('"');
    }
    putchar(']');return 0;
}
void _start(void){exit(run());}
