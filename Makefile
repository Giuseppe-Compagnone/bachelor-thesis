.PHONY: all pdf english clean
all: pdf english
pdf: SOURCE = main
english: SOURCE = english
pdf english:
	latexmk -pdf -interaction=nonstopmode -halt-on-error -file-line-error -outdir=build $(SOURCE).tex
clean:
	latexmk -C -outdir=build main.tex english.tex
