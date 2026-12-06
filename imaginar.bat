set /p VERSAO=<.versao

echo CRIANDO IMAGEM... VERSAO %VERSAO%
docker build -t apimockbuilder:%VERSAO% .

docker run --rm -d -p 7000:6767 --name amb%VERSAO% apimockbuilder:%VERSAO%