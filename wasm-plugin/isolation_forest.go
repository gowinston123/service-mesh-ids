package main

// Isolation Forest — 자동 생성
// 피처: [경로길이, 메서드코드(0=GET,1=POST,2=기타), UA길이, 헤더수]

const (
    ifScoreThreshold = float32(-0.593845)
    ifAvgPath        = float32(7.487782)
)

func tree0(x [4]float32) float32 {
    if x[1] <= 0.961166 {
        if x[3] <= 10.298085 {
            if x[0] <= 6.842985 {
                if x[3] <= 5.780468 {
                    if x[3] <= 4.870944 {
                        return 5.000000
                    } else {
                        if x[0] <= 4.851048 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    }
                } else {
                    if x[3] <= 6.786454 {
                        return 5.000000
                    } else {
                        if x[0] <= 4.200353 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[0] <= 10.074694 {
                    if x[0] <= 9.642133 {
                        if x[0] <= 8.193475 {
                            return 8.327020
                        } else {
                            return 8.327020
                        }
                    } else {
                        if x[0] <= 9.785127 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[3] <= 3.009402 {
                        if x[0] <= 16.709498 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[3] <= 4.057112 {
                            return 6.000000
                        } else {
                            return 11.508753
                        }
                    }
                }
            }
        } else {
            if x[0] <= 13.668532 {
                if x[0] <= 8.384198 {
                    if x[0] <= 7.988972 {
                        if x[3] <= 11.524932 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[2] <= 59.229168 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            } else {
                return 3.000000
            }
        }
    } else {
        if x[0] <= 10.603112 {
            if x[1] <= 1.430662 {
                if x[2] <= 60.224412 {
                    if x[2] <= 22.394263 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[3] <= 7.013327 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            } else {
                return 3.000000
            }
        } else {
            if x[3] <= 6.310755 {
                return 3.000000
            } else {
                if x[3] <= 8.677541 {
                    return 4.000000
                } else {
                    if x[0] <= 11.969402 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            }
        }
    }
}

func tree1(x [4]float32) float32 {
    if x[2] <= 82.267883 {
        if x[2] <= 33.318502 {
            if x[3] <= 6.523335 {
                if x[0] <= 12.398030 {
                    if x[1] <= 0.056481 {
                        if x[2] <= 24.426664 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    } else {
                        if x[2] <= 13.732076 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[3] <= 5.760604 {
                        return 5.000000
                    } else {
                        if x[3] <= 6.393187 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[3] <= 9.503112 {
                    if x[2] <= 15.933023 {
                        return 5.000000
                    } else {
                        if x[2] <= 20.087790 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    }
                } else {
                    if x[2] <= 16.326288 {
                        if x[2] <= 15.772117 {
                            return 7.851656
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[3] <= 10.450676 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    }
                }
            }
        } else {
            if x[3] <= 8.274994 {
                if x[2] <= 49.249490 {
                    if x[1] <= 0.878178 {
                        if x[3] <= 5.946198 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[2] <= 61.704625 {
                        if x[3] <= 7.407317 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[2] <= 67.499008 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[0] <= 12.904639 {
                    if x[2] <= 56.493503 {
                        if x[2] <= 49.941265 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[2] <= 64.000244 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    return 4.000000
                }
            }
        }
    } else {
        if x[2] <= 123.944239 {
            if x[1] <= 0.837521 {
                if x[0] <= 12.868570 {
                    if x[3] <= 6.723732 {
                        if x[0] <= 3.868398 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    } else {
                        if x[3] <= 12.193456 {
                            return 8.327020
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[2] <= 98.510660 {
                        return 5.000000
                    } else {
                        if x[2] <= 113.758012 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[3] <= 7.504378 {
                    return 4.000000
                } else {
                    if x[0] <= 7.019854 {
                        return 5.000000
                    } else {
                        if x[2] <= 107.435211 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        } else {
            if x[2] <= 136.916725 {
                if x[0] <= 15.890349 {
                    if x[2] <= 134.900075 {
                        return 5.000000
                    } else {
                        if x[0] <= 10.574812 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[2] <= 133.048362 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            } else {
                if x[0] <= 13.824316 {
                    if x[2] <= 144.741786 {
                        if x[2] <= 142.414389 {
                            return 7.207392
                        } else {
                            return 7.000000
                        }
                    } else {
                        if x[0] <= 7.674574 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    return 4.000000
                }
            }
        }
    }
}

func tree2(x [4]float32) float32 {
    if x[2] <= 86.746971 {
        if x[0] <= 5.140790 {
            if x[3] <= 5.025905 {
                return 3.000000
            } else {
                if x[0] <= 4.657994 {
                    if x[0] <= 4.164526 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    return 4.000000
                }
            }
        } else {
            if x[3] <= 10.567678 {
                if x[3] <= 8.015099 {
                    if x[2] <= 32.932277 {
                        if x[0] <= 7.163697 {
                            return 6.000000
                        } else {
                            return 7.207392
                        }
                    } else {
                        if x[1] <= 0.699639 {
                            return 9.023665
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[2] <= 25.843936 {
                        if x[0] <= 16.355239 {
                            return 7.851656
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[0] <= 8.993405 {
                            return 7.207392
                        } else {
                            return 7.851656
                        }
                    }
                }
            } else {
                if x[3] <= 11.996317 {
                    if x[0] <= 12.398107 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    return 4.000000
                }
            }
        }
    } else {
        if x[2] <= 94.877799 {
            if x[2] <= 91.965235 {
                return 3.000000
            } else {
                if x[2] <= 92.816666 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            }
        } else {
            if x[0] <= 14.099181 {
                if x[2] <= 116.116160 {
                    if x[2] <= 98.722189 {
                        if x[1] <= 1.623730 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[0] <= 4.820667 {
                            return 6.000000
                        } else {
                            return 9.023665
                        }
                    }
                } else {
                    if x[1] <= 0.637292 {
                        if x[3] <= 7.520283 {
                            return 8.327020
                        } else {
                            return 9.296252
                        }
                    } else {
                        if x[0] <= 8.132674 {
                            return 7.000000
                        } else {
                            return 7.000000
                        }
                    }
                }
            } else {
                if x[0] <= 17.951860 {
                    if x[3] <= 11.526264 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    return 4.000000
                }
            }
        }
    }
}

func tree3(x [4]float32) float32 {
    if x[2] <= 55.157649 {
        if x[0] <= 5.342420 {
            if x[2] <= 25.814219 {
                if x[1] <= 0.155212 {
                    if x[3] <= 5.947444 {
                        return 5.000000
                    } else {
                        if x[2] <= 15.036596 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    return 4.000000
                }
            } else {
                if x[0] <= 3.253127 {
                    if x[0] <= 1.756208 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[0] <= 4.429658 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            }
        } else {
            if x[3] <= 7.469109 {
                if x[2] <= 34.403844 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            } else {
                if x[0] <= 16.329658 {
                    if x[0] <= 7.532583 {
                        return 5.000000
                    } else {
                        if x[3] <= 9.134970 {
                            return 8.706640
                        } else {
                            return 7.207392
                        }
                    }
                } else {
                    if x[3] <= 9.238769 {
                        return 5.000000
                    } else {
                        if x[3] <= 11.827680 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        }
    } else {
        if x[3] <= 9.596216 {
            if x[0] <= 15.178754 {
                if x[3] <= 7.534103 {
                    if x[0] <= 8.818621 {
                        if x[1] <= 0.416416 {
                            return 8.327020
                        } else {
                            return 7.000000
                        }
                    } else {
                        if x[2] <= 82.930785 {
                            return 7.000000
                        } else {
                            return 9.535537
                        }
                    }
                } else {
                    if x[2] <= 129.740004 {
                        if x[1] <= 0.794317 {
                            return 8.327020
                        } else {
                            return 7.000000
                        }
                    } else {
                        if x[0] <= 12.238951 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[2] <= 85.927066 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            }
        } else {
            if x[1] <= 0.387540 {
                if x[2] <= 66.880890 {
                    return 4.000000
                } else {
                    if x[2] <= 116.824540 {
                        if x[0] <= 8.015852 {
                            return 7.000000
                        } else {
                            return 7.207392
                        }
                    } else {
                        if x[0] <= 5.979154 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    }
                }
            } else {
                return 3.000000
            }
        }
    }
}

func tree4(x [4]float32) float32 {
    if x[1] <= 0.341580 {
        if x[2] <= 105.253309 {
            if x[2] <= 19.528661 {
                if x[2] <= 7.321274 {
                    return 4.000000
                } else {
                    if x[2] <= 12.016304 {
                        return 5.000000
                    } else {
                        if x[2] <= 14.067506 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[3] <= 7.772791 {
                    if x[3] <= 6.584126 {
                        if x[0] <= 5.830205 {
                            return 6.000000
                        } else {
                            return 8.706640
                        }
                    } else {
                        if x[3] <= 7.617615 {
                            return 9.535537
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[2] <= 31.695714 {
                        if x[2] <= 23.177129 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[3] <= 9.385085 {
                            return 7.851656
                        } else {
                            return 8.327020
                        }
                    }
                }
            }
        } else {
            if x[0] <= 8.335349 {
                if x[3] <= 10.295293 {
                    if x[3] <= 9.094046 {
                        if x[0] <= 7.684317 {
                            return 7.851656
                        } else {
                            return 7.207392
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[2] <= 115.518087 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            } else {
                if x[3] <= 9.854588 {
                    if x[0] <= 9.944913 {
                        return 5.000000
                    } else {
                        if x[0] <= 13.579306 {
                            return 7.207392
                        } else {
                            return 7.851656
                        }
                    }
                } else {
                    if x[2] <= 119.073547 {
                        return 5.000000
                    } else {
                        if x[3] <= 10.471777 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        }
    } else {
        if x[3] <= 9.020354 {
            if x[2] <= 38.256088 {
                if x[0] <= 12.289131 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            } else {
                if x[2] <= 75.227305 {
                    return 4.000000
                } else {
                    if x[3] <= 6.403085 {
                        if x[2] <= 89.607662 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[0] <= 13.299414 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        } else {
            if x[3] <= 10.481361 {
                return 3.000000
            } else {
                return 3.000000
            }
        }
    }
}

func tree5(x [4]float32) float32 {
    if x[3] <= 9.348804 {
        if x[2] <= 24.075577 {
            if x[2] <= 20.788814 {
                if x[3] <= 8.879039 {
                    if x[0] <= 6.173900 {
                        return 5.000000
                    } else {
                        if x[2] <= 9.686212 {
                            return 6.000000
                        } else {
                            return 7.207392
                        }
                    }
                } else {
                    return 4.000000
                }
            } else {
                return 3.000000
            }
        } else {
            if x[2] <= 133.289696 {
                if x[1] <= 1.900306 {
                    if x[2] <= 95.243687 {
                        if x[1] <= 0.680384 {
                            return 11.143309
                        } else {
                            return 8.327020
                        }
                    } else {
                        if x[0] <= 5.377656 {
                            return 6.000000
                        } else {
                            return 8.706640
                        }
                    }
                } else {
                    if x[3] <= 6.619643 {
                        return 5.000000
                    } else {
                        if x[3] <= 7.885335 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[2] <= 147.006456 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            }
        }
    } else {
        if x[2] <= 95.750671 {
            if x[2] <= 56.609165 {
                if x[0] <= 15.571360 {
                    if x[2] <= 22.740703 {
                        if x[0] <= 7.627228 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[3] <= 10.580302 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    return 4.000000
                }
            } else {
                if x[3] <= 11.200277 {
                    if x[1] <= 1.551181 {
                        if x[0] <= 13.610602 {
                            return 7.207392
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[3] <= 11.567765 {
                        return 5.000000
                    } else {
                        if x[0] <= 11.710554 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        } else {
            if x[0] <= 13.090167 {
                if x[0] <= 8.497798 {
                    return 4.000000
                } else {
                    if x[3] <= 12.348230 {
                        if x[1] <= 0.955997 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                }
            } else {
                return 3.000000
            }
        }
    }
}

func tree6(x [4]float32) float32 {
    if x[2] <= 16.979410 {
        if x[0] <= 8.116111 {
            if x[0] <= 4.126487 {
                return 3.000000
            } else {
                if x[0] <= 5.993192 {
                    if x[0] <= 5.365347 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    return 4.000000
                }
            }
        } else {
            if x[2] <= 12.843683 {
                if x[0] <= 9.177005 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            } else {
                if x[1] <= 0.752317 {
                    if x[2] <= 14.787896 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    return 4.000000
                }
            }
        }
    } else {
        if x[2] <= 83.883090 {
            if x[0] <= 5.028595 {
                if x[1] <= 0.595097 {
                    if x[2] <= 57.882368 {
                        if x[3] <= 6.292665 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    return 4.000000
                }
            } else {
                if x[3] <= 9.924307 {
                    if x[3] <= 7.608342 {
                        if x[0] <= 8.141913 {
                            return 7.851656
                        } else {
                            return 9.023665
                        }
                    } else {
                        if x[3] <= 8.343007 {
                            return 7.000000
                        } else {
                            return 8.706640
                        }
                    }
                } else {
                    if x[2] <= 65.363667 {
                        return 5.000000
                    } else {
                        if x[2] <= 71.168626 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        } else {
            if x[2] <= 97.427993 {
                if x[2] <= 93.448200 {
                    if x[3] <= 9.502229 {
                        if x[2] <= 91.668755 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[3] <= 8.806341 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            } else {
                if x[0] <= 6.424782 {
                    if x[2] <= 131.470410 {
                        if x[2] <= 103.467805 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[1] <= 0.715508 {
                        if x[0] <= 13.743518 {
                            return 10.565879
                        } else {
                            return 7.207392
                        }
                    } else {
                        if x[0] <= 9.943090 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        }
    }
}

func tree7(x [4]float32) float32 {
    if x[1] <= 0.749662 {
        if x[0] <= 9.319952 {
            if x[2] <= 14.634286 {
                if x[0] <= 5.263787 {
                    return 4.000000
                } else {
                    if x[2] <= 8.563995 {
                        return 5.000000
                    } else {
                        if x[3] <= 7.114203 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            } else {
                if x[0] <= 4.505912 {
                    if x[3] <= 9.225879 {
                        if x[3] <= 6.175141 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[0] <= 7.475876 {
                        if x[2] <= 78.162657 {
                            return 8.706640
                        } else {
                            return 8.327020
                        }
                    } else {
                        if x[2] <= 107.424042 {
                            return 7.207392
                        } else {
                            return 8.327020
                        }
                    }
                }
            }
        } else {
            if x[0] <= 14.485712 {
                if x[0] <= 11.905154 {
                    if x[2] <= 13.553838 {
                        if x[2] <= 6.235094 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[0] <= 11.119670 {
                            return 7.851656
                        } else {
                            return 8.706640
                        }
                    }
                } else {
                    if x[3] <= 8.198105 {
                        if x[0] <= 12.789174 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[3] <= 9.052007 {
                            return 7.000000
                        } else {
                            return 7.000000
                        }
                    }
                }
            } else {
                if x[0] <= 19.764454 {
                    if x[3] <= 6.744264 {
                        return 5.000000
                    } else {
                        if x[3] <= 9.219772 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[3] <= 9.628803 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                }
            }
        }
    } else {
        if x[0] <= 14.209519 {
            if x[2] <= 62.392132 {
                return 3.000000
            } else {
                if x[2] <= 104.791921 {
                    if x[1] <= 1.813614 {
                        if x[0] <= 7.084679 {
                            return 6.000000
                        } else {
                            return 7.000000
                        }
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[0] <= 8.979665 {
                        return 5.000000
                    } else {
                        if x[3] <= 9.603173 {
                            return 7.851656
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        } else {
            if x[3] <= 8.507846 {
                return 3.000000
            } else {
                return 3.000000
            }
        }
    }
}

func tree8(x [4]float32) float32 {
    if x[3] <= 3.020397 {
        return 1.000000
    } else {
        if x[3] <= 9.677042 {
            if x[3] <= 4.239642 {
                if x[3] <= 3.948230 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            } else {
                if x[0] <= 16.226576 {
                    if x[2] <= 63.061834 {
                        if x[3] <= 7.516992 {
                            return 9.296252
                        } else {
                            return 7.851656
                        }
                    } else {
                        if x[3] <= 5.911932 {
                            return 7.000000
                        } else {
                            return 11.143309
                        }
                    }
                } else {
                    if x[0] <= 17.443936 {
                        return 5.000000
                    } else {
                        if x[2] <= 24.482336 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                }
            }
        } else {
            if x[0] <= 6.713562 {
                if x[3] <= 10.141027 {
                    if x[0] <= 3.409613 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    if x[2] <= 104.171522 {
                        if x[2] <= 25.345789 {
                            return 7.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                }
            } else {
                if x[0] <= 6.981109 {
                    return 4.000000
                } else {
                    if x[2] <= 17.088249 {
                        if x[0] <= 10.677664 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[2] <= 34.709744 {
                            return 7.851656
                        } else {
                            return 9.941420
                        }
                    }
                }
            }
        }
    }
}

func tree9(x [4]float32) float32 {
    if x[3] <= 11.079983 {
        if x[0] <= 21.703522 {
            if x[2] <= 87.254288 {
                if x[0] <= 16.866206 {
                    if x[0] <= 6.253263 {
                        if x[2] <= 56.332711 {
                            return 7.207392
                        } else {
                            return 6.000000
                        }
                    } else {
                        if x[1] <= 0.739130 {
                            return 10.931969
                        } else {
                            return 7.000000
                        }
                    }
                } else {
                    if x[0] <= 18.559151 {
                        if x[3] <= 7.451978 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    } else {
                        return 5.000000
                    }
                }
            } else {
                if x[2] <= 105.936757 {
                    if x[2] <= 104.105559 {
                        if x[2] <= 95.505454 {
                            return 6.000000
                        } else {
                            return 8.706640
                        }
                    } else {
                        if x[1] <= 0.132233 {
                            return 6.000000
                        } else {
                            return 6.000000
                        }
                    }
                } else {
                    if x[1] <= 0.355707 {
                        if x[2] <= 124.586191 {
                            return 9.296252
                        } else {
                            return 8.706640
                        }
                    } else {
                        if x[0] <= 4.767822 {
                            return 6.000000
                        } else {
                            return 8.327020
                        }
                    }
                }
            }
        } else {
            return 2.000000
        }
    } else {
        if x[0] <= 8.269353 {
            if x[3] <= 11.599216 {
                return 3.000000
            } else {
                if x[0] <= 6.720461 {
                    return 4.000000
                } else {
                    return 4.000000
                }
            }
        } else {
            if x[3] <= 13.636662 {
                if x[1] <= 0.544052 {
                    if x[2] <= 103.873522 {
                        return 5.000000
                    } else {
                        return 5.000000
                    }
                } else {
                    return 4.000000
                }
            } else {
                return 3.000000
            }
        }
    }
}


func pow2neg(x float32) float32 {
    x = x * 0.693147
    result := float32(1.0)
    term := float32(1.0)
    for i := 1; i <= 10; i++ {
        term *= -x / float32(i)
        result += term
    }
    if result < 0 {
        result = 0.001
    }
    return result
}

func isolationScore(x [4]float32) float32 {
    trees := []func([4]float32) float32{
        tree0,
        tree1,
        tree2,
        tree3,
        tree4,
        tree5,
        tree6,
        tree7,
        tree8,
        tree9,
    }
    var sumDepth float32
    for _, tree := range trees {
        sumDepth += tree(x)
    }
    avgDepth := sumDepth / float32(len(trees))
    return -pow2neg(avgDepth / ifAvgPath)
}

func isAnomaly(x [4]float32) bool {
    return isolationScore(x) < ifScoreThreshold
}
