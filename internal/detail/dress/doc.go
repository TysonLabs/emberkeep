// Package dress holds the recipes of the world's fine detail (#459,
// docs/detail.md): one recipe a file, and each registers itself from an
// init (detail.RegisterBlock, detail.RegisterPlace). The client imports
// the package for that alone.
//
// To add a recipe, add a file and its test. Do not edit another recipe's
// file, and keep no list of recipes: the registry is the list.
package dress
