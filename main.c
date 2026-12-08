#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

#define BUFSIZE 4096

int main(int argc, char *argv[]) {
  if (argc < 2) {
    return 1;
  }
  char *filename = argv[1];
  char buffer[BUFSIZE];

  int fd = open(filename, O_RDONLY);
  const char *errMsg;

  if (fd == -1) {
    switch (errno) {
    case ENOENT:
      errMsg = "File doesn't exist\n";
      break;
    case EACCES:
      errMsg = "Permission denied\n";
      break;
    default:
      errMsg = "Could not open file\n";
      break;
    }

    write(STDERR_FILENO, errMsg, strlen(errMsg));
    return 1;
  }
  ssize_t n;

  while ((n = read(fd, buffer, BUFSIZE)) > 0) {
    write(STDOUT_FILENO, buffer, n);
  }
  write(STDOUT_FILENO, "\n", 1);

  close(fd);
  return 0;
}