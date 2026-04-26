
package service

import (
    "io"
    "mime/multipart"
    "os"
)

func saveFile(file *multipart.FileHeader, path string) error {
    src, err := file.Open()
    if err != nil {
        return err
    }
    defer src.Close()

    dst, err := os.Create(path)
    if err != nil {
        return err
    }
    defer dst.Close()

    _, err = io.Copy(dst, src)
    return err
}